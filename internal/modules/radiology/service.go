package radiology

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/dberr"
	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis radiologi.
type Service interface {
	Exams(ctx context.Context, search, modality string) ([]ExamRow, error)
	CreateOrders(ctx context.Context, req OrderRequest, userID int64) ([]OrderRow, error)
	Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error)
	Detail(ctx context.Context, id int64) (*OrderDetail, error)
	Schedule(ctx context.Context, id int64, req ScheduleRequest) (*OrderDetail, error)
	Start(ctx context.Context, id int64) (*OrderDetail, error)
	Perform(ctx context.Context, id int64, req PerformRequest, userID int64) (*OrderDetail, error)
	SaveReport(ctx context.Context, id int64, req ReportRequest, userID int64) (*OrderDetail, error)
	SignReport(ctx context.Context, id int64, userID int64) (*OrderDetail, error)
	Addendum(ctx context.Context, id int64, req AddendumRequest, userID int64) (*OrderDetail, error)
	Cancel(ctx context.Context, id int64, reason string) (*OrderDetail, error)
}

type service struct {
	db        *gorm.DB
	repo      Repository
	viewerURL string
}

// NewService membuat Service; viewerURL adalah template PACS viewer ({uid}, {accession}), boleh kosong.
func NewService(db *gorm.DB, repo Repository, viewerURL string) Service {
	return &service{db: db, repo: repo, viewerURL: strings.TrimSpace(viewerURL)}
}

// ionizing: modalitas dengan radiasi pengion (wajib skrining kehamilan).
var ionizing = map[string]bool{"CR": true, "DX": true, "CT": true, "XA": true, "MG": true, "NM": true, "PT": true, "RF": true, "BMD": true}

var nextActions = map[string][]string{
	"DIORDER":       {"SCHEDULE", "START", "PERFORM", "CANCEL"},
	"TERJADWAL":     {"SCHEDULE", "START", "PERFORM", "CANCEL"},
	"DIPERIKSA":     {"PERFORM"},
	"MENUNGGU_BACA": {"REPORT"},
	"DIBACA":        {"REPORT", "SIGN"},
	"FINAL":         {"ADDENDUM"},
}

func (s *service) Exams(ctx context.Context, search, modality string) ([]ExamRow, error) {
	rows, err := s.repo.Exams(ctx, strings.TrimSpace(search), modality, nil)
	if rows == nil {
		rows = []ExamRow{}
	}
	for i := range rows {
		rows[i].IsIonizing = ionizing[rows[i].Modality]
	}
	return rows, err
}

func ageYears(birth, on time.Time) int {
	y := on.Year() - birth.Year()
	if on.YearDay() < birth.YearDay() {
		y--
	}
	return y
}

func (s *service) CreateOrders(ctx context.Context, req OrderRequest, userID int64) ([]OrderRow, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	ids := []int64{}
	for _, id := range req.ExamIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	exams, err := s.repo.Exams(ctx, "", "", ids)
	if err != nil {
		return nil, err
	}
	if len(exams) != len(ids) {
		return nil, response.Unprocessable("Ada pemeriksaan yang tidak ditemukan/tidak aktif", map[string]string{"exam_ids": "Periksa daftar pemeriksaan"})
	}
	prio := req.Priority
	if prio == "" {
		prio = "ROUTINE"
	}
	info := strings.TrimSpace(req.ClinicalInfo)
	if info == "" {
		return nil, response.Unprocessable("Informasi klinis wajib diisi", map[string]string{"clinical_info": "Wajib diisi"})
	}
	var created []int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		reg, err := clinical.GetRegistration(ctx, tx, req.RegistrationID, true)
		if err != nil {
			return err
		}
		if reg.Status == "BATAL" || reg.Status == "SELESAI" || reg.Status == "PULANG" {
			return response.Conflict("Kunjungan sudah ditutup (" + reg.Status + ")")
		}
		var pt struct {
			Gender    string
			BirthDate time.Time
		}
		if err := tx.Raw("SELECT gender, birth_date FROM patients WHERE id = ?", reg.PatientID).Scan(&pt).Error; err != nil {
			return err
		}
		justification := clinical.Clean(req.Justification)
		age := ageYears(pt.BirthDate, time.Now())
		fertile := pt.Gender == "P" && age >= 10 && age <= 55
		for _, x := range exams {
			if ionizing[x.Modality] && fertile {
				if req.PregnancyStatus == nil {
					return response.Unprocessable("Status kehamilan wajib diisi untuk pasien perempuan usia subur (pemeriksaan radiasi pengion)",
						map[string]string{"pregnancy_status": "Wajib diisi"})
				}
				if *req.PregnancyStatus != "TIDAK" && justification == nil {
					return response.Unprocessable("Pasien hamil/kemungkinan hamil: justifikasi klinis wajib diisi atau pilih USG/MRI",
						map[string]string{"justification": "Wajib diisi"})
				}
			}
			if x.ContrastRequired {
				if req.CreatinineValue == nil {
					return response.Unprocessable(x.Name+" memakai kontras: nilai kreatinin wajib diisi", map[string]string{"creatinine_value": "Wajib diisi"})
				}
				if req.CreatinineValue.GreaterThan(decimal.RequireFromString("1.5")) && justification == nil {
					return response.Unprocessable("Kreatinin > 1,5 mg/dL (risiko nefropati kontras): justifikasi wajib diisi",
						map[string]string{"justification": "Wajib diisi"})
				}
			}
		}
		clinicalInfo := info
		if justification != nil {
			clinicalInfo += "\nJustifikasi: " + *justification
		}
		now := time.Now()
		for _, x := range exams {
			no, err := docnumber.Daily(ctx, tx, "RAD_ORDER", "RAD", now, 5)
			if err != nil {
				return err
			}
			// Accession number DICOM (maks 16 karakter): A + YYMMDD + 5 digit.
			period := now.Format("060102")
			n, err := docnumber.Next(ctx, tx, "RAD_ACCESSION", period)
			if err != nil {
				return err
			}
			o := &Order{OrderNo: no, AccessionNo: fmt.Sprintf("A%s%05d", period, n), RegistrationID: reg.ID, PatientID: reg.PatientID,
				ExamID: x.ID, OrderedBy: &st.EmployeeID, Priority: prio, ClinicalInfo: &clinicalInfo, PregnancyStatus: req.PregnancyStatus,
				CreatinineValue: req.CreatinineValue, Status: "DIORDER", OrderedAt: now}
			if err := s.repo.WithTx(tx).CreateOrder(ctx, o); err != nil {
				return err
			}
			created = append(created, o.ID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]OrderRow, 0, len(created))
	for _, id := range created {
		row, err := s.repo.OrderRow(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, *row)
	}
	return out, nil
}

func (s *service) Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error) {
	q.Search = strings.TrimSpace(q.Search)
	rows, err := s.repo.Orders(ctx, q)
	if rows == nil {
		rows = []OrderRow{}
	}
	return rows, err
}

func (s *service) Detail(ctx context.Context, id int64) (*OrderDetail, error) {
	row, err := s.repo.OrderRow(ctx, id)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	d := &OrderDetail{OrderRow: *row}
	if d.Study, err = s.repo.StudyRow(ctx, id); err != nil {
		return nil, err
	}
	if d.Report, err = s.repo.ReportRow(ctx, id); err != nil {
		return nil, err
	}
	if d.PriorStudies, err = s.repo.Prior(ctx, row.PatientID, id); err != nil {
		return nil, err
	}
	if d.PriorStudies == nil {
		d.PriorStudies = []OrderRow{}
	}
	d.NextActions = nextActions[row.Status]
	if d.NextActions == nil {
		d.NextActions = []string{}
	}
	return d, nil
}

func (s *service) withOrder(ctx context.Context, id int64, allowed []string, fn func(tx *gorm.DB, repo Repository, o *Order) error) (*OrderDetail, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		o, err := repo.GetOrder(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		ok := false
		for _, a := range allowed {
			if o.Status == a {
				ok = true
			}
		}
		if !ok {
			return response.Conflict("Aksi tidak diizinkan pada status " + o.Status)
		}
		return fn(tx, repo, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

// Schedule menjadwalkan pemeriksaan dan menandai order terkirim ke DICOM Modality Worklist.
func (s *service) Schedule(ctx context.Context, id int64, req ScheduleRequest) (*OrderDetail, error) {
	at, err := clinical.ParseTime("scheduled_at", &req.ScheduledAt)
	if err != nil {
		return nil, err
	}
	if at.Before(time.Now().Add(-30 * time.Minute)) {
		return nil, response.Unprocessable("Jadwal tidak boleh di masa lalu", map[string]string{"scheduled_at": "Tidak valid"})
	}
	return s.withOrder(ctx, id, []string{"DIORDER", "TERJADWAL"}, func(tx *gorm.DB, repo Repository, o *Order) error {
		now := time.Now()
		o.ScheduledAt, o.ModalityAet, o.WorklistSentAt, o.Status = &at, clinical.Clean(req.ModalityAet), &now, "TERJADWAL"
		return repo.SaveOrder(ctx, o)
	})
}

func (s *service) Start(ctx context.Context, id int64) (*OrderDetail, error) {
	return s.withOrder(ctx, id, []string{"DIORDER", "TERJADWAL"}, func(tx *gorm.DB, repo Repository, o *Order) error {
		o.Status = "DIPERIKSA"
		return repo.SaveOrder(ctx, o)
	})
}

func (s *service) buildViewerURL(uid, accession string) *string {
	if s.viewerURL == "" {
		return nil
	}
	u := strings.NewReplacer("{uid}", uid, "{accession}", accession).Replace(s.viewerURL)
	return &u
}

// Perform mencatat studi selesai diakuisisi; StudyInstanceUID dibuat otomatis (root 2.25 UUID-derived) bila kosong.
func (s *service) Perform(ctx context.Context, id int64, req PerformRequest, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if req.DoseDlpMgycm != nil && req.DoseDlpMgycm.IsNegative() {
		return nil, response.Unprocessable("Dosis tidak valid", map[string]string{"dose_dlp_mgycm": "Tidak boleh negatif"})
	}
	if req.PacsViewerURL != nil {
		u := strings.TrimSpace(*req.PacsViewerURL)
		if u != "" && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			return nil, response.Unprocessable("URL viewer harus diawali http:// atau https://", map[string]string{"pacs_viewer_url": "Tidak valid"})
		}
	}
	return s.withOrder(ctx, id, []string{"DIORDER", "TERJADWAL", "DIPERIKSA"}, func(tx *gorm.DB, repo Repository, o *Order) error {
		var modality string
		if err := tx.Raw("SELECT modality FROM rad_exams WHERE id = ?", o.ExamID).Scan(&modality).Error; err != nil {
			return err
		}
		uid := ""
		if req.StudyInstanceUID != nil {
			uid = strings.TrimSpace(*req.StudyInstanceUID)
		}
		if uid == "" {
			uid = fmt.Sprintf("2.25.%d%06d", time.Now().UnixNano(), o.ID%1000000)
		}
		for _, ch := range uid {
			if (ch < '0' || ch > '9') && ch != '.' {
				return response.Unprocessable("StudyInstanceUID hanya boleh angka dan titik", map[string]string{"study_instance_uid": "Format DICOM UID"})
			}
		}
		now := time.Now()
		study := &Study{OrderID: o.ID, StudyInstanceUID: uid, Modality: &modality, StudyDate: &now, SeriesCount: req.SeriesCount,
			ImageCount: req.ImageCount, PerformedBy: &st.EmployeeID, DoseDlpMgycm: req.DoseDlpMgycm}
		if req.PacsViewerURL != nil && strings.TrimSpace(*req.PacsViewerURL) != "" {
			u := strings.TrimSpace(*req.PacsViewerURL)
			study.PacsViewerURL = &u
		} else {
			study.PacsViewerURL = s.buildViewerURL(uid, o.AccessionNo)
		}
		if err := repo.SaveStudy(ctx, study); err != nil {
			if _, ok := dberr.UniqueViolation(err); ok {
				return response.Conflict("StudyInstanceUID sudah terdaftar pada order lain")
			}
			return err
		}
		o.Status = "MENUNGGU_BACA"
		return repo.SaveOrder(ctx, o)
	})
}

func (s *service) requireRadiologistDoctor(ctx context.Context, userID int64, sign bool) (*clinical.Staff, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(sign); err != nil {
		return nil, err
	}
	ok, err := s.repo.IsRadiologist(ctx, *st.DoctorID)
	if err != nil {
		return nil, err
	}
	// PPDS radiologi boleh menyusun draf; tanda tangan hanya dokter Sp.Rad.
	if !ok && (sign || !st.IsTrainee()) {
		return nil, response.NewError(403, "Ekspertise hanya dapat dibuat/ditandatangani dokter spesialis radiologi")
	}
	return st, nil
}

func (s *service) SaveReport(ctx context.Context, id int64, req ReportRequest, userID int64) (*OrderDetail, error) {
	st, err := s.requireRadiologistDoctor(ctx, userID, false)
	if err != nil {
		return nil, err
	}
	findings, impression := strings.TrimSpace(req.Findings), strings.TrimSpace(req.Impression)
	if findings == "" || impression == "" {
		return nil, response.Unprocessable("Temuan dan kesan wajib diisi", map[string]string{"findings": "Wajib diisi", "impression": "Wajib diisi"})
	}
	return s.withOrder(ctx, id, []string{"MENUNGGU_BACA", "DIBACA"}, func(tx *gorm.DB, repo Repository, o *Order) error {
		rep, err := repo.GetReport(ctx, o.ID, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if rep == nil {
			rep = &Report{OrderID: o.ID, Status: "DRAFT"}
		}
		if rep.Status != "DRAFT" {
			return response.Conflict("Ekspertise sudah final; gunakan addendum")
		}
		if study, err := repo.GetStudy(ctx, o.ID); err == nil {
			rep.StudyID = &study.ID
		}
		rep.Findings, rep.Impression, rep.Recommendation, rep.IsCritical = &findings, &impression, clinical.Clean(req.Recommendation), req.IsCritical
		if rep.RadiologistID == nil || !st.IsTrainee() {
			rep.RadiologistID = st.DoctorID
		}
		if err := repo.SaveReport(ctx, rep); err != nil {
			return err
		}
		o.Status = "DIBACA"
		return repo.SaveOrder(ctx, o)
	})
}

func signReport(rep *Report, o *Order, signer int64, at time.Time) error {
	hash, err := clinical.Sign(map[string]any{"accession": o.AccessionNo, "findings": rep.Findings, "impression": rep.Impression,
		"recommendation": rep.Recommendation, "critical": rep.IsCritical}, signer, at)
	if err != nil {
		return err
	}
	rep.SignatureHash, rep.VerifiedAt = &hash, &at
	return nil
}

func (s *service) SignReport(ctx context.Context, id int64, userID int64) (*OrderDetail, error) {
	st, err := s.requireRadiologistDoctor(ctx, userID, true)
	if err != nil {
		return nil, err
	}
	return s.withOrder(ctx, id, []string{"DIBACA"}, func(tx *gorm.DB, repo Repository, o *Order) error {
		rep, err := repo.GetReport(ctx, o.ID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if rep.Status != "DRAFT" {
			return response.Conflict("Ekspertise sudah ditandatangani")
		}
		rep.Status, rep.RadiologistID = "FINAL", st.DoctorID
		if err := signReport(rep, o, st.EmployeeID, time.Now()); err != nil {
			return err
		}
		if err := repo.SaveReport(ctx, rep); err != nil {
			return err
		}
		o.Status = "FINAL"
		return repo.SaveOrder(ctx, o)
	})
}

// Addendum menambahkan catatan pada ekspertise FINAL tanpa menghapus isi asli; ditandatangani ulang.
func (s *service) Addendum(ctx context.Context, id int64, req AddendumRequest, userID int64) (*OrderDetail, error) {
	st, err := s.requireRadiologistDoctor(ctx, userID, true)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return nil, response.Unprocessable("Isi addendum wajib diisi", map[string]string{"text": "Wajib diisi"})
	}
	return s.withOrder(ctx, id, []string{"FINAL"}, func(tx *gorm.DB, repo Repository, o *Order) error {
		rep, err := repo.GetReport(ctx, o.ID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		now := time.Now()
		f := ""
		if rep.Findings != nil {
			f = *rep.Findings
		}
		f += fmt.Sprintf("\n\nADDENDUM (%s, %s):\n%s", now.Format("02/01/2006 15:04"), st.FullName, text)
		rep.Findings, rep.Status = &f, "ADDENDUM"
		if err := signReport(rep, o, st.EmployeeID, now); err != nil {
			return err
		}
		return repo.SaveReport(ctx, rep)
	})
}

func (s *service) Cancel(ctx context.Context, id int64, reason string) (*OrderDetail, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, response.Unprocessable("Alasan wajib diisi", map[string]string{"reason": "Wajib diisi"})
	}
	return s.withOrder(ctx, id, []string{"DIORDER", "TERJADWAL"}, func(tx *gorm.DB, repo Repository, o *Order) error {
		info := "[DIBATALKAN: " + reason + "]"
		if o.ClinicalInfo != nil {
			info = *o.ClinicalInfo + "\n" + info
		}
		o.ClinicalInfo, o.Status = &info, "BATAL"
		return repo.SaveOrder(ctx, o)
	})
}

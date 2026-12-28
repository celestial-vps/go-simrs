package adt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/internal/modules/registration"
	"github.com/rs-simrs/go-simrs/pkg/dberr"
	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Registrar membuat registrasi rawat inap (registration.Service).
type Registrar interface {
	RegisterInpatient(ctx context.Context, tx *gorm.DB, in registration.InpatientInput) (*registration.Registration, error)
}

// Service adalah logika bisnis ADT.
type Service interface {
	BedMap(ctx context.Context, q BedMapQuery) (*BedMapResponse, error)
	Wards(ctx context.Context) ([]WardLookup, error)
	SetBedStatus(ctx context.Context, bedID int64, status string) (*BedItem, error)

	ListReservations(ctx context.Context, status string, page, perPage int) ([]ReservationResponse, int64, error)
	Reserve(ctx context.Context, req ReservationRequest, userID int64) (*Reservation, error)
	CancelReservation(ctx context.Context, id int64) error

	ListAdmissions(ctx context.Context, q AdmissionQuery) ([]AdmissionResponse, int64, error)
	GetAdmission(ctx context.Context, id int64) (*AdmissionResponse, error)
	Admit(ctx context.Context, req AdmitRequest, userID int64) (*AdmissionResponse, error)
	Transfer(ctx context.Context, id int64, req TransferRequest, userID int64) (*AdmissionResponse, error)
	SaveDischargePlan(ctx context.Context, id int64, req DischargePlanRequest, userID int64) (*DischargePlanResponse, error)
	Discharge(ctx context.Context, id int64, req DischargeRequest) (*AdmissionResponse, error)
	CancelAdmission(ctx context.Context, id int64, reason string) (*AdmissionResponse, error)
}

type service struct {
	db        *gorm.DB
	repo      Repository
	registrar Registrar
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository, registrar Registrar) Service {
	return &service{db: db, repo: repo, registrar: registrar}
}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

func clean(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

// parseDateTime menerima RFC3339 atau "YYYY-MM-DDTHH:MM" (waktu lokal).
func parseDateTime(field, raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, response.Unprocessable("Format waktu tidak valid", map[string]string{field: "Format YYYY-MM-DDTHH:MM"})
}

// classFromMember memetakan hak kelas penjamin (1/2/3/VIP) ke kelas bangsal.
func classFromMember(mc *string) *string {
	if mc == nil {
		return nil
	}
	m := strings.ToUpper(strings.TrimSpace(*mc))
	var v string
	switch m {
	case "1", "I", "KELAS_1", "KELAS 1":
		v = "KELAS_1"
	case "2", "II", "KELAS_2", "KELAS 2":
		v = "KELAS_2"
	case "3", "III", "KELAS_3", "KELAS 3":
		v = "KELAS_3"
	case "VIP", "VVIP":
		v = m
	default:
		return nil
	}
	return &v
}

// checkGender memastikan jenis kelamin pasien sesuai kebijakan bangsal.
func checkGender(w *Ward, gender string) error {
	if w == nil {
		return nil
	}
	switch w.GenderPolicy {
	case "LAKI":
		if gender != "L" {
			return response.Unprocessable("Bangsal "+w.Name+" khusus pasien laki-laki", map[string]string{"bed_id": "Kebijakan gender bangsal"})
		}
	case "PEREMPUAN":
		if gender != "P" {
			return response.Unprocessable("Bangsal "+w.Name+" khusus pasien perempuan", map[string]string{"bed_id": "Kebijakan gender bangsal"})
		}
	}
	return nil
}

// ensureBedUsable memastikan bed siap ditempati pasien (tersedia, atau direservasi untuk pasien yang sama).
func ensureBedUsable(ctx context.Context, repo Repository, b *Bed, patientID int64) (*Reservation, error) {
	if !b.IsActive || b.Ward == nil || !b.Ward.IsActive {
		return nil, response.Unprocessable("Bed/bangsal tidak aktif", map[string]string{"bed_id": "Tidak aktif"})
	}
	switch b.Status {
	case "AVAILABLE":
		return nil, nil
	case "RESERVED":
		res, err := repo.ActiveReservationForBed(ctx, b.ID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil // reservasi sudah tidak aktif, status bed tertinggal
			}
			return nil, err
		}
		if res.PatientID != patientID {
			return nil, response.Conflict("Bed " + b.BedCode + " sudah direservasi untuk pasien lain")
		}
		return res, nil
	default:
		return nil, response.Conflict(fmt.Sprintf("Bed %s berstatus %s dan tidak dapat ditempati", b.BedCode, b.Status))
	}
}

// ================================================================ Peta bed

func (s *service) BedMap(ctx context.Context, q BedMapQuery) (*BedMapResponse, error) {
	if _, err := s.repo.ExpireReservations(ctx); err != nil {
		return nil, err
	}
	rows, err := s.repo.BedMap(ctx, q)
	if err != nil {
		return nil, err
	}
	out := &BedMapResponse{Wards: []WardMap{}, Summary: map[string]int{}, Generated: time.Now()}
	index := map[int64]int{}
	for _, r := range rows {
		i, ok := index[r.WardID]
		if !ok {
			out.Wards = append(out.Wards, WardMap{WardID: r.WardID, WardName: r.WardName, WardClass: r.WardClass,
				GenderPolicy: r.GenderPolicy, IsCriticalCare: r.IsCriticalCare, Counts: map[string]int{}, Beds: []BedItem{}})
			i = len(out.Wards) - 1
			index[r.WardID] = i
		}
		w := &out.Wards[i]
		w.Beds = append(w.Beds, BedItem{BedID: r.BedID, BedCode: r.BedCode, Status: r.BedStatus, RoomID: r.RoomID, RoomName: r.RoomName,
			AdmissionID: r.AdmissionID, PatientID: r.PatientID, MedicalRecordNo: r.MedicalRecordNo, PatientName: r.PatientName,
			PatientGender: r.PatientGender, OccupiedSince: r.OccupiedSince, ReservationID: r.ReservationID, ReservedFor: r.ReservedFor,
			ReservedUntil: r.ReservedUntil})
		w.Counts[r.BedStatus]++
		w.Total++
		out.Summary[r.BedStatus]++
		out.Total++
	}
	for i := range out.Wards {
		w := &out.Wards[i]
		if w.Total > 0 {
			w.OccupancyPct = math.Round(float64(w.Counts["OCCUPIED"])/float64(w.Total)*10000) / 100
		}
	}
	return out, nil
}

func (s *service) Wards(ctx context.Context) ([]WardLookup, error) {
	rows, err := s.repo.ListWards(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]WardLookup, len(rows))
	for i, w := range rows {
		out[i] = WardLookup{ID: w.ID, Code: w.Code, Name: w.Name, WardClass: w.WardClass, GenderPolicy: w.GenderPolicy, IsCriticalCare: w.IsCriticalCare}
	}
	return out, nil
}

// SetBedStatus mengubah status bed secara manual. OCCUPIED/RESERVED hanya diatur sistem (admisi & reservasi).
func (s *service) SetBedStatus(ctx context.Context, bedID int64, status string) (*BedItem, error) {
	var b *Bed
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		var err error
		if b, err = repo.LockBed(ctx, bedID); err != nil {
			return notFoundOr(err)
		}
		occupied, err := repo.BedHasOpenAssignment(ctx, bedID)
		if err != nil {
			return err
		}
		if occupied {
			return response.Conflict("Bed sedang ditempati pasien; gunakan mutasi atau pemulangan")
		}
		if b.Status == "RESERVED" {
			if _, err := repo.ActiveReservationForBed(ctx, bedID); err == nil {
				return response.Conflict("Bed memiliki reservasi aktif; batalkan reservasi terlebih dahulu")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		if err := repo.UpdateBedStatus(ctx, bedID, status); err != nil {
			return err
		}
		b.Status = status
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &BedItem{BedID: b.ID, BedCode: b.BedCode, Status: b.Status, RoomID: b.RoomID}, nil
}

// ================================================================ Reservasi

func (s *service) ListReservations(ctx context.Context, status string, page, perPage int) ([]ReservationResponse, int64, error) {
	if _, err := s.repo.ExpireReservations(ctx); err != nil {
		return nil, 0, err
	}
	rows, total, err := s.repo.ListReservations(ctx, status, page, perPage)
	if rows == nil {
		rows = []ReservationResponse{}
	}
	return rows, total, err
}

func (s *service) Reserve(ctx context.Context, req ReservationRequest, userID int64) (*Reservation, error) {
	from, err := parseDateTime("reserved_from", req.ReservedFrom)
	if err != nil {
		return nil, err
	}
	until, err := parseDateTime("reserved_until", req.ReservedUntil)
	if err != nil {
		return nil, err
	}
	if !until.After(from) {
		return nil, response.Unprocessable("Rentang reservasi tidak valid", map[string]string{"reserved_until": "Harus setelah waktu mulai"})
	}
	if until.Before(time.Now()) {
		return nil, response.Unprocessable("Reservasi sudah lewat waktu", map[string]string{"reserved_until": "Harus di masa depan"})
	}
	if until.Sub(from) > 72*time.Hour {
		return nil, response.Unprocessable("Reservasi maksimal 72 jam", map[string]string{"reserved_until": "Maksimal 72 jam"})
	}
	res := &Reservation{PatientID: req.PatientID, BedID: req.BedID, RegistrationID: req.RegistrationID, ReservedFrom: from,
		ReservedUntil: until, Status: "AKTIF", Notes: clean(req.Notes)}
	if userID > 0 {
		res.CreatedBy = &userID
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if _, err := repo.ExpireReservations(ctx); err != nil {
			return err
		}
		p, err := repo.GetPatient(ctx, req.PatientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Pasien tidak ditemukan", map[string]string{"patient_id": "Tidak ditemukan"})
			}
			return err
		}
		if p.Status != "AKTIF" || p.IsDeceased {
			return response.Unprocessable("Pasien tidak aktif/meninggal", map[string]string{"patient_id": "Tidak dapat direservasi"})
		}
		b, err := repo.LockBed(ctx, req.BedID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Bed tidak ditemukan", map[string]string{"bed_id": "Tidak ditemukan"})
			}
			return err
		}
		if b.Status != "AVAILABLE" || !b.IsActive {
			return response.Conflict(fmt.Sprintf("Bed %s berstatus %s; hanya bed AVAILABLE yang dapat direservasi", b.BedCode, b.Status))
		}
		if err := checkGender(b.Ward, p.Gender); err != nil {
			return err
		}
		if err := repo.CreateReservation(ctx, res); err != nil {
			return err
		}
		return repo.UpdateBedStatus(ctx, b.ID, "RESERVED")
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *service) CancelReservation(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		res, err := repo.GetReservation(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if res.Status != "AKTIF" {
			return response.Conflict("Reservasi berstatus " + res.Status)
		}
		b, err := repo.LockBed(ctx, res.BedID)
		if err != nil {
			return err
		}
		if err := repo.UpdateReservation(ctx, id, map[string]any{"status": "DIBATALKAN"}); err != nil {
			return err
		}
		if b.Status == "RESERVED" {
			if _, err := repo.ActiveReservationForBed(ctx, b.ID); errors.Is(err, gorm.ErrRecordNotFound) {
				return repo.UpdateBedStatus(ctx, b.ID, "AVAILABLE")
			} else if err != nil {
				return err
			}
		}
		return nil
	})
}

// ================================================================ Admisi

func toAdmissionResponse(r *admissionRow) AdmissionResponse {
	out := AdmissionResponse{
		ID: r.ID, AdmissionNo: r.AdmissionNo, RegistrationID: r.RegistrationID, RegistrationNo: r.RegistrationNo, PayerName: r.PayerName,
		PatientID: r.PatientID, MedicalRecordNo: r.MedicalRecordNo, PatientName: r.PatientName, PatientGender: r.PatientGender,
		PatientBirthDate: response.DateString(r.PatientBirth), AdmittedAt: r.AdmittedAt, AdmissionSource: r.AdmissionSource,
		DPJPID: r.DPJPID, DPJPName: r.DPJPName, WardClassRight: r.WardClassRight, WardClassActual: r.WardClassActual,
		DiagnosisOnAdmit: r.DiagnosisOnAdmit, PlannedLOSDays: r.PlannedLOSDays, SPRINo: r.SPRINo, BedID: r.BedID, BedCode: r.BedCode,
		RoomName: r.RoomName, WardID: r.WardID, WardName: r.WardName, WardClass: r.WardClass, DischargedAt: r.DischargedAt,
		DischargeType: r.DischargeType, DischargeCondition: r.DischargeCondition, DeathAt: r.DeathAt, Status: r.Status,
	}
	end := time.Now()
	if r.DischargedAt != nil {
		end = *r.DischargedAt
	}
	out.LOSDays = max(response.DaysBetween(r.AdmittedAt, end), 1)
	return out
}

func toPlanResponse(p *DischargePlan) *DischargePlanResponse {
	out := &DischargePlanResponse{ID: p.ID, PlannedDate: response.DatePtr(p.PlannedDate), NeedsHomeCare: p.NeedsHomeCare,
		NeedsEquipment: p.NeedsEquipment, EducationGiven: p.EducationGiven, TransportPlan: p.TransportPlan, MedicationPlan: p.MedicationPlan,
		FollowUpPlan: p.FollowUpPlan, SocialIssues: p.SocialIssues, Checklist: map[string]bool{}, Status: p.Status, UpdatedAt: p.UpdatedAt}
	if p.Checklist != nil {
		_ = json.Unmarshal([]byte(*p.Checklist), &out.Checklist)
	}
	return out
}

func (s *service) ListAdmissions(ctx context.Context, q AdmissionQuery) ([]AdmissionResponse, int64, error) {
	rows, total, err := s.repo.ListAdmissions(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]AdmissionResponse, len(rows))
	for i := range rows {
		out[i] = toAdmissionResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) GetAdmission(ctx context.Context, id int64) (*AdmissionResponse, error) {
	r, err := s.repo.GetAdmissionRow(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toAdmissionResponse(r)
	hist, err := s.repo.History(ctx, id)
	if err != nil {
		return nil, err
	}
	out.History = make([]AssignmentResponse, len(hist))
	for i, h := range hist {
		out.History[i] = AssignmentResponse{ID: h.ID, BedID: h.BedID, BedCode: h.BedCode, RoomName: h.RoomName, WardName: h.WardName,
			WardClass: h.WardClass, StartAt: h.StartAt, EndAt: h.EndAt, Reason: h.Reason, Notes: h.MutationNotes}
	}
	if p, err := s.repo.GetPlan(ctx, id); err == nil {
		out.DischargePlan = toPlanResponse(p)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &out, nil
}

func (s *service) Admit(ctx context.Context, req AdmitRequest, userID int64) (*AdmissionResponse, error) {
	var admissionID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if _, err := repo.ExpireReservations(ctx); err != nil {
			return err
		}
		p, err := repo.GetPatient(ctx, req.PatientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Pasien tidak ditemukan", map[string]string{"patient_id": "Tidak ditemukan"})
			}
			return err
		}
		ok, err := repo.DoctorExists(ctx, req.DPJPID)
		if err != nil {
			return err
		}
		if !ok {
			return response.Unprocessable("DPJP tidak ditemukan", map[string]string{"dpjp_id": "Tidak ditemukan"})
		}
		b, err := repo.LockBed(ctx, req.BedID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Bed tidak ditemukan", map[string]string{"bed_id": "Tidak ditemukan"})
			}
			return err
		}
		res, err := ensureBedUsable(ctx, repo, b, p.ID)
		if err != nil {
			return err
		}
		if err := checkGender(b.Ward, p.Gender); err != nil {
			return err
		}

		dpjp := req.DPJPID
		reg, err := s.registrar.RegisterInpatient(ctx, tx, registration.InpatientInput{
			PatientID: p.ID, ParentRegistrationID: req.ParentRegistrationID, PayerID: req.PayerID, MemberClass: req.MemberClass,
			DoctorID: &dpjp, ReferralNo: req.ReferralNo, ReferralFrom: req.ReferralFrom, VisitReason: req.DiagnosisOnAdmit,
			SEPNo: req.SEPNo, RegisteredBy: userID,
		})
		if err != nil {
			return err
		}

		no, err := docnumber.Monthly(ctx, tx, "ADMISSION", "ADM", time.Now(), 5)
		if err != nil {
			return err
		}
		right := clean(req.WardClassRight)
		if right == nil {
			right = classFromMember(reg.MemberClass)
		}
		actual := b.Ward.WardClass
		a := &Admission{RegistrationID: reg.ID, PatientID: p.ID, AdmissionNo: no, AdmittedAt: time.Now(), AdmissionSource: req.AdmissionSource,
			DPJPID: &dpjp, WardClassRight: right, WardClassActual: &actual, DiagnosisOnAdmit: clean(req.DiagnosisOnAdmit),
			PlannedLOSDays: req.PlannedLOSDays, SPRINo: clean(req.SPRINo), Status: "DIRAWAT"}
		if userID > 0 {
			a.CreatedBy = &userID
		}
		if err := repo.CreateAdmission(ctx, a); err != nil {
			if name, ok := dberr.UniqueViolation(err); ok && name == "uq_admissions_patient_active" {
				return response.Conflict("Pasien masih memiliki admisi rawat inap yang aktif")
			}
			return err
		}
		as := &Assignment{AdmissionID: a.ID, BedID: b.ID, StartAt: a.AdmittedAt, Reason: "MASUK"}
		if userID > 0 {
			as.AssignedBy = &userID
		}
		if err := repo.CreateAssignment(ctx, as); err != nil {
			if _, ok := dberr.UniqueViolation(err); ok {
				return response.Conflict("Bed " + b.BedCode + " baru saja ditempati pasien lain")
			}
			return err
		}
		if res != nil {
			if err := repo.UpdateReservation(ctx, res.ID, map[string]any{"status": "DIGUNAKAN"}); err != nil {
				return err
			}
		}
		admissionID = a.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetAdmission(ctx, admissionID)
}

func activeAdmission(ctx context.Context, repo Repository, id int64) (*Admission, error) {
	a, err := repo.GetAdmission(ctx, id, true)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if a.Status != "DIRAWAT" && a.Status != "PERSIAPAN_PULANG" {
		return nil, response.Conflict("Admisi berstatus " + a.Status)
	}
	return a, nil
}

func (s *service) Transfer(ctx context.Context, id int64, req TransferRequest, userID int64) (*AdmissionResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, err := activeAdmission(ctx, repo, id)
		if err != nil {
			return err
		}
		cur, err := repo.OpenAssignment(ctx, a.ID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Conflict("Admisi tidak memiliki bed aktif")
			}
			return err
		}
		if cur.BedID == req.BedID {
			return response.Unprocessable("Bed tujuan sama dengan bed saat ini", map[string]string{"bed_id": "Pilih bed lain"})
		}
		p, err := repo.GetPatient(ctx, a.PatientID)
		if err != nil {
			return err
		}
		b, err := repo.LockBed(ctx, req.BedID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Bed tujuan tidak ditemukan", map[string]string{"bed_id": "Tidak ditemukan"})
			}
			return err
		}
		res, err := ensureBedUsable(ctx, repo, b, p.ID)
		if err != nil {
			return err
		}
		if err := checkGender(b.Ward, p.Gender); err != nil {
			return err
		}
		if (req.Reason == "KE_ICU" && !b.Ward.IsCriticalCare) || (req.Reason == "DARI_ICU" && b.Ward.IsCriticalCare) {
			return response.Unprocessable("Alasan mutasi tidak sesuai jenis bangsal tujuan", map[string]string{"reason": "Periksa bangsal tujuan (ICU/non-ICU)"})
		}
		now := time.Now()
		if err := repo.CloseAssignment(ctx, cur.ID, now); err != nil {
			return err
		}
		as := &Assignment{AdmissionID: a.ID, BedID: b.ID, StartAt: now, Reason: req.Reason, MutationNotes: clean(req.Notes)}
		if userID > 0 {
			as.AssignedBy = &userID
		}
		if err := repo.CreateAssignment(ctx, as); err != nil {
			if _, ok := dberr.UniqueViolation(err); ok {
				return response.Conflict("Bed " + b.BedCode + " baru saja ditempati pasien lain")
			}
			return err
		}
		if res != nil {
			if err := repo.UpdateReservation(ctx, res.ID, map[string]any{"status": "DIGUNAKAN"}); err != nil {
				return err
			}
		}
		return repo.UpdateAdmission(ctx, a.ID, map[string]any{"ward_class_actual": b.Ward.WardClass})
	})
	if err != nil {
		return nil, err
	}
	return s.GetAdmission(ctx, id)
}

func (s *service) SaveDischargePlan(ctx context.Context, id int64, req DischargePlanRequest, userID int64) (*DischargePlanResponse, error) {
	planned, err := response.ParseOptionalDate("planned_date", req.PlannedDate)
	if err != nil {
		return nil, err
	}
	var plan *DischargePlan
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, err := activeAdmission(ctx, repo, id)
		if err != nil {
			return err
		}
		adm := a.AdmittedAt.In(time.Local)
		admitDay := time.Date(adm.Year(), adm.Month(), adm.Day(), 0, 0, 0, 0, time.Local)
		if planned != nil && planned.Before(admitDay) {
			return response.Unprocessable("Rencana tanggal pulang sebelum tanggal masuk", map[string]string{"planned_date": "Tidak valid"})
		}
		plan, err = repo.GetPlan(ctx, id)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			plan = &DischargePlan{AdmissionID: id}
		}
		if plan.Status == "SELESAI" {
			return response.Conflict("Rencana pulang sudah selesai")
		}
		checklist := req.Checklist
		if checklist == nil {
			checklist = map[string]bool{}
		}
		raw, err := json.Marshal(checklist)
		if err != nil {
			return err
		}
		rawStr := string(raw)
		plan.PlannedDate, plan.NeedsHomeCare, plan.NeedsEquipment, plan.EducationGiven = planned, req.NeedsHomeCare, req.NeedsEquipment, req.EducationGiven
		plan.TransportPlan, plan.MedicationPlan, plan.FollowUpPlan, plan.SocialIssues = clean(req.TransportPlan), clean(req.MedicationPlan), clean(req.FollowUpPlan), clean(req.SocialIssues)
		plan.Checklist, plan.Status = &rawStr, req.Status
		if userID > 0 {
			plan.PreparedBy = &userID
		}
		if err := repo.SavePlan(ctx, plan); err != nil {
			return err
		}
		next := "DIRAWAT"
		if req.Status == "SIAP" {
			next = "PERSIAPAN_PULANG"
		}
		return repo.UpdateAdmission(ctx, id, map[string]any{"status": next})
	})
	if err != nil {
		return nil, err
	}
	return toPlanResponse(plan), nil
}

func (s *service) Discharge(ctx context.Context, id int64, req DischargeRequest) (*AdmissionResponse, error) {
	at, err := parseDateTime("discharged_at", req.DischargedAt)
	if err != nil {
		return nil, err
	}
	if at.After(time.Now().Add(5 * time.Minute)) {
		return nil, response.Unprocessable("Waktu pulang tidak boleh di masa depan", map[string]string{"discharged_at": "Tidak valid"})
	}
	var death *time.Time
	if req.DischargeType == "MENINGGAL" {
		if req.DeathAt == nil || strings.TrimSpace(*req.DeathAt) == "" {
			return nil, response.Unprocessable("Waktu meninggal wajib diisi", map[string]string{"death_at": "Wajib diisi"})
		}
		d, err := parseDateTime("death_at", *req.DeathAt)
		if err != nil {
			return nil, err
		}
		if d.After(at) {
			return nil, response.Unprocessable("Waktu meninggal setelah waktu pulang", map[string]string{"death_at": "Tidak valid"})
		}
		death = &d
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, err := activeAdmission(ctx, repo, id)
		if err != nil {
			return err
		}
		if at.Before(a.AdmittedAt) {
			return response.Unprocessable("Waktu pulang sebelum waktu masuk", map[string]string{"discharged_at": "Tidak valid"})
		}
		if death != nil && death.Before(a.AdmittedAt) {
			return response.Unprocessable("Waktu meninggal sebelum waktu masuk", map[string]string{"death_at": "Tidak valid"})
		}
		cur, err := repo.OpenAssignment(ctx, a.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if cur != nil {
			end := at
			if end.Before(cur.StartAt) {
				end = cur.StartAt
			}
			if err := repo.CloseAssignment(ctx, cur.ID, end); err != nil {
				return err
			}
		}
		fields := map[string]any{"status": "PULANG", "discharged_at": at, "discharge_type": req.DischargeType,
			"discharge_condition": clean(req.DischargeCondition), "death_at": death}
		if err := repo.UpdateAdmission(ctx, a.ID, fields); err != nil {
			return err
		}
		if err := repo.UpdateRegistration(ctx, a.RegistrationID, map[string]any{"status": "PULANG", "closed_at": at}); err != nil {
			return err
		}
		if plan, err := repo.GetPlan(ctx, a.ID); err == nil {
			plan.Status = "SELESAI"
			if err := repo.SavePlan(ctx, plan); err != nil {
				return err
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if death != nil {
			return repo.MarkPatientDeceased(ctx, a.PatientID, *death)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetAdmission(ctx, id)
}

// CancelAdmission membatalkan admisi yang salah input (maksimal 24 jam setelah masuk).
func (s *service) CancelAdmission(ctx context.Context, id int64, reason string) (*AdmissionResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, err := activeAdmission(ctx, repo, id)
		if err != nil {
			return err
		}
		if time.Since(a.AdmittedAt) > 24*time.Hour {
			return response.Conflict("Admisi lebih dari 24 jam tidak dapat dibatalkan; gunakan pemulangan")
		}
		cur, err := repo.OpenAssignment(ctx, a.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := time.Now()
		if cur != nil {
			if err := repo.CloseAssignment(ctx, cur.ID, now); err != nil {
				return err
			}
			// Bed belum benar-benar dipakai: kembalikan langsung ke AVAILABLE (trigger mengubahnya ke CLEANING).
			if err := repo.UpdateBedStatus(ctx, cur.BedID, "AVAILABLE"); err != nil {
				return err
			}
		}
		if err := repo.UpdateAdmission(ctx, a.ID, map[string]any{"status": "BATAL", "discharge_condition": nil}); err != nil {
			return err
		}
		return repo.UpdateRegistration(ctx, a.RegistrationID, map[string]any{"status": "BATAL", "closed_at": now,
			"visit_reason": gorm.Expr("concat_ws(' | ', visit_reason, ?::text)", "Admisi dibatalkan: "+strings.TrimSpace(reason))})
	})
	if err != nil {
		return nil, err
	}
	return s.GetAdmission(ctx, id)
}

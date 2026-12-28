package customer_care

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis customer care.
type Service interface {
	ListComplaints(ctx context.Context, q ComplaintQuery) ([]ComplaintResponse, int64, error)
	GetComplaint(ctx context.Context, id int64) (*ComplaintResponse, error)
	CreateComplaint(ctx context.Context, req ComplaintRequest) (*ComplaintResponse, error)
	UpdateComplaint(ctx context.Context, id int64, req ComplaintRequest) (*ComplaintResponse, error)
	AssignComplaint(ctx context.Context, id, userID int64) (*ComplaintResponse, error)
	ResolveComplaint(ctx context.Context, id int64, resolution string) (*ComplaintResponse, error)
	CloseComplaint(ctx context.Context, id int64) (*ComplaintResponse, error)
	EscalateComplaint(ctx context.Context, id int64) (*ComplaintResponse, error)
	DeleteComplaint(ctx context.Context, id int64) error
	ComplaintSummary(ctx context.Context, from, to time.Time) (*ComplaintSummary, error)

	ListSurveys(ctx context.Context, from, to time.Time, unitID int64, page, perPage int) ([]SurveyResponse, int64, error)
	CreateSurvey(ctx context.Context, req SurveyRequest) (*SurveyResponse, error)
	IKMSummary(ctx context.Context, from, to time.Time, unitID int64) (*IKMSummary, error)

	ListReminders(ctx context.Context, q ReminderQuery) ([]ReminderResponse, int64, error)
	CreateReminder(ctx context.Context, req ReminderRequest) (*ReminderResponse, error)
	SetReminderStatus(ctx context.Context, id int64, status string) (*ReminderResponse, error)

	LookupUsers(ctx context.Context, search string) ([]UserLookup, error)
	LookupUnits(ctx context.Context, search string) ([]UnitLookup, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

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

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// SLADuration adalah batas waktu penyelesaian pengaduan berdasarkan tingkat keparahan.
func SLADuration(severity string) time.Duration {
	switch severity {
	case "TINGGI", "KRITIS":
		return 24 * time.Hour
	case "SEDANG":
		return 3 * 24 * time.Hour
	default:
		return 7 * 24 * time.Hour
	}
}

// ================================================================ Pengaduan

func toComplaintResponse(r *complaintRow) ComplaintResponse {
	out := ComplaintResponse{
		ID: r.ID, TicketNo: r.TicketNo, PatientID: r.PatientID, PatientName: r.PatientName, MedicalRecordNo: r.MedicalRecordNo,
		ReporterName: r.ReporterName, ReporterContact: r.ReporterContact, Channel: r.Channel, Category: r.Category, UnitID: r.UnitID,
		UnitName: r.UnitName, Description: r.Description, Severity: r.Severity, Status: r.Status, AssignedTo: r.AssignedTo,
		AssigneeName: r.AssigneeName, DueAt: r.DueAt, Resolution: r.Resolution, ResolvedAt: r.ResolvedAt,
		FirstResponseAt: r.FirstResponseAt, CreatedAt: r.CreatedAt,
	}
	open := r.Status == "BARU" || r.Status == "DIPROSES" || r.Status == "DIESKALASI"
	out.IsOverdue = open && r.DueAt != nil && time.Now().After(*r.DueAt)
	return out
}

func (s *service) complaint(ctx context.Context, id int64) (*ComplaintResponse, error) {
	r, err := s.repo.GetComplaintRow(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toComplaintResponse(r)
	return &out, nil
}

func (s *service) ListComplaints(ctx context.Context, q ComplaintQuery) ([]ComplaintResponse, int64, error) {
	rows, total, err := s.repo.ListComplaints(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ComplaintResponse, len(rows))
	for i := range rows {
		out[i] = toComplaintResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) GetComplaint(ctx context.Context, id int64) (*ComplaintResponse, error) {
	return s.complaint(ctx, id)
}

func (s *service) validateComplaint(ctx context.Context, req ComplaintRequest) error {
	if req.PatientID != nil {
		ok, err := s.repo.PatientExists(ctx, *req.PatientID)
		if err != nil {
			return err
		}
		if !ok {
			return response.Unprocessable("Pasien tidak ditemukan", map[string]string{"patient_id": "Tidak ditemukan"})
		}
	} else if clean(req.ReporterName) == nil {
		return response.Unprocessable("Nama pelapor wajib diisi bila bukan pasien terdaftar", map[string]string{"reporter_name": "Wajib diisi"})
	}
	if req.UnitID != nil {
		ok, err := s.repo.UnitExists(ctx, *req.UnitID)
		if err != nil {
			return err
		}
		if !ok {
			return response.Unprocessable("Unit tidak ditemukan", map[string]string{"unit_id": "Tidak ditemukan"})
		}
	}
	return nil
}

func (s *service) CreateComplaint(ctx context.Context, req ComplaintRequest) (*ComplaintResponse, error) {
	if err := s.validateComplaint(ctx, req); err != nil {
		return nil, err
	}
	now := time.Now()
	due := now.Add(SLADuration(req.Severity))
	c := &Complaint{PatientID: req.PatientID, ReporterName: clean(req.ReporterName), ReporterContact: clean(req.ReporterContact),
		Channel: req.Channel, Category: strings.ToUpper(strings.TrimSpace(req.Category)), UnitID: req.UnitID,
		Description: strings.TrimSpace(req.Description), Severity: req.Severity, Status: "BARU", DueAt: &due}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		no, err := docnumber.Daily(ctx, tx, "COMPLAINT", "CC", now, 4)
		if err != nil {
			return err
		}
		c.TicketNo = no
		return s.repo.WithTx(tx).CreateComplaint(ctx, c)
	})
	if err != nil {
		return nil, err
	}
	return s.complaint(ctx, c.ID)
}

func (s *service) UpdateComplaint(ctx context.Context, id int64, req ComplaintRequest) (*ComplaintResponse, error) {
	if err := s.validateComplaint(ctx, req); err != nil {
		return nil, err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		c, err := repo.GetComplaint(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if c.Status == "SELESAI" || c.Status == "DITUTUP" {
			return response.Conflict("Pengaduan sudah diselesaikan dan tidak dapat diubah")
		}
		due := c.CreatedAt.Add(SLADuration(req.Severity))
		return repo.UpdateComplaint(ctx, id, map[string]any{
			"patient_id": req.PatientID, "reporter_name": clean(req.ReporterName), "reporter_contact": clean(req.ReporterContact),
			"channel": req.Channel, "category": strings.ToUpper(strings.TrimSpace(req.Category)), "unit_id": req.UnitID,
			"description": strings.TrimSpace(req.Description), "severity": req.Severity, "due_at": due,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.complaint(ctx, id)
}

// transition memperbarui pengaduan setelah memvalidasi status asal.
func (s *service) transition(ctx context.Context, id int64, from []string, build func(c *Complaint) map[string]any) (*ComplaintResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		c, err := repo.GetComplaint(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		allowed := false
		for _, f := range from {
			if c.Status == f {
				allowed = true
				break
			}
		}
		if !allowed {
			return response.Conflict(fmt.Sprintf("Pengaduan %s berstatus %s; aksi tidak dapat dilakukan", c.TicketNo, c.Status))
		}
		return repo.UpdateComplaint(ctx, id, build(c))
	})
	if err != nil {
		return nil, err
	}
	return s.complaint(ctx, id)
}

func (s *service) AssignComplaint(ctx context.Context, id, userID int64) (*ComplaintResponse, error) {
	ok, err := s.repo.UserActive(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, response.Unprocessable("Petugas tidak ditemukan/aktif", map[string]string{"user_id": "Tidak ditemukan"})
	}
	return s.transition(ctx, id, []string{"BARU", "DIPROSES", "DIESKALASI"}, func(c *Complaint) map[string]any {
		f := map[string]any{"assigned_to": userID, "status": "DIPROSES"}
		if c.FirstResponseAt == nil {
			f["first_response_at"] = time.Now()
		}
		return f
	})
}

func (s *service) ResolveComplaint(ctx context.Context, id int64, resolution string) (*ComplaintResponse, error) {
	return s.transition(ctx, id, []string{"BARU", "DIPROSES", "DIESKALASI"}, func(c *Complaint) map[string]any {
		now := time.Now()
		f := map[string]any{"status": "SELESAI", "resolution": strings.TrimSpace(resolution), "resolved_at": now}
		if c.FirstResponseAt == nil {
			f["first_response_at"] = now
		}
		return f
	})
}

func (s *service) CloseComplaint(ctx context.Context, id int64) (*ComplaintResponse, error) {
	return s.transition(ctx, id, []string{"SELESAI"}, func(*Complaint) map[string]any {
		return map[string]any{"status": "DITUTUP"}
	})
}

func (s *service) EscalateComplaint(ctx context.Context, id int64) (*ComplaintResponse, error) {
	return s.transition(ctx, id, []string{"BARU", "DIPROSES"}, func(c *Complaint) map[string]any {
		f := map[string]any{"status": "DIESKALASI"}
		if c.FirstResponseAt == nil {
			f["first_response_at"] = time.Now()
		}
		return f
	})
}

func (s *service) DeleteComplaint(ctx context.Context, id int64) error {
	c, err := s.repo.GetComplaint(ctx, id, false)
	if err != nil {
		return notFoundOr(err)
	}
	if c.Status != "BARU" {
		return response.Conflict("Hanya pengaduan berstatus BARU (salah input) yang dapat dihapus")
	}
	return s.repo.DeleteComplaint(ctx, id)
}

func (s *service) ComplaintSummary(ctx context.Context, from, to time.Time) (*ComplaintSummary, error) {
	return s.repo.ComplaintSummary(ctx, from, to)
}

// ================================================================ Survei IKM

// ikmGrade mengembalikan mutu pelayanan berdasarkan nilai IKM (Permenpan RB No. 14/2017).
func ikmGrade(v float64) (string, string) {
	switch {
	case v >= 88.31:
		return "A", "Sangat Baik"
	case v >= 76.61:
		return "B", "Baik"
	case v >= 65.00:
		return "C", "Kurang Baik"
	case v >= 25.00:
		return "D", "Tidak Baik"
	default:
		return "-", "Belum ada data"
	}
}

func toSurveyResponse(r *surveyRow) SurveyResponse {
	out := SurveyResponse{ID: r.ID, PatientID: r.PatientID, PatientName: r.PatientName, RegistrationID: r.RegistrationID,
		UnitID: r.UnitID, UnitName: r.UnitName, SurveyDate: response.DateString(r.SurveyDate), Answers: map[string]int{},
		IKMScore: r.IKMScore, Comment: r.Comment, Channel: r.Channel, CreatedAt: r.CreatedAt}
	_ = json.Unmarshal([]byte(r.Answers), &out.Answers)
	return out
}

func (s *service) ListSurveys(ctx context.Context, from, to time.Time, unitID int64, page, perPage int) ([]SurveyResponse, int64, error) {
	rows, total, err := s.repo.ListSurveys(ctx, from, to, unitID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]SurveyResponse, len(rows))
	for i := range rows {
		out[i] = toSurveyResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) CreateSurvey(ctx context.Context, req SurveyRequest) (*SurveyResponse, error) {
	fields := map[string]string{}
	answers := map[string]int{}
	sum := 0
	for _, e := range IKMElements {
		v, ok := req.Answers[e.Code]
		if !ok {
			fields["answers."+e.Code] = "Wajib diisi"
			continue
		}
		if v < 1 || v > 4 {
			fields["answers."+e.Code] = "Nilai 1-4"
			continue
		}
		answers[e.Code] = v
		sum += v
	}
	for k := range req.Answers {
		if _, ok := answers[k]; !ok && fields["answers."+k] == "" {
			fields["answers."+k] = "Unsur tidak dikenal"
		}
	}
	if len(fields) > 0 {
		return nil, response.Unprocessable("Jawaban survei tidak lengkap/valid", fields)
	}
	date := response.Today()
	if req.SurveyDate != nil && strings.TrimSpace(*req.SurveyDate) != "" {
		d, err := response.ParseDate("survey_date", *req.SurveyDate)
		if err != nil {
			return nil, err
		}
		if d.After(date) {
			return nil, response.Unprocessable("Tanggal survei di masa depan", map[string]string{"survey_date": "Tidak valid"})
		}
		date = d
	}
	if req.RegistrationID != nil {
		pid, err := s.repo.RegistrationOf(ctx, *req.RegistrationID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, response.Unprocessable("Registrasi tidak ditemukan", map[string]string{"registration_id": "Tidak ditemukan"})
			}
			return nil, err
		}
		if req.PatientID == nil {
			req.PatientID = &pid
		} else if *req.PatientID != pid {
			return nil, response.Unprocessable("Registrasi bukan milik pasien ini", map[string]string{"registration_id": "Tidak sesuai"})
		}
	}
	if req.PatientID != nil {
		ok, err := s.repo.PatientExists(ctx, *req.PatientID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, response.Unprocessable("Pasien tidak ditemukan", map[string]string{"patient_id": "Tidak ditemukan"})
		}
	}
	if req.UnitID != nil {
		ok, err := s.repo.UnitExists(ctx, *req.UnitID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, response.Unprocessable("Unit tidak ditemukan", map[string]string{"unit_id": "Tidak ditemukan"})
		}
	}
	raw, err := json.Marshal(answers)
	if err != nil {
		return nil, err
	}
	score := round2(float64(sum) / float64(len(IKMElements)) * 25)
	channel := req.Channel
	if channel == "" {
		channel = "KIOSK"
	}
	sv := &Survey{PatientID: req.PatientID, RegistrationID: req.RegistrationID, UnitID: req.UnitID, SurveyDate: date,
		Answers: string(raw), IKMScore: &score, Comment: clean(req.Comment), Channel: channel}
	if err := s.repo.CreateSurvey(ctx, sv); err != nil {
		return nil, err
	}
	out := toSurveyResponse(&surveyRow{Survey: *sv})
	return &out, nil
}

// IKMSummary menghitung NRR per unsur dan IKM = (Σ NRR / 9) x 25.
func (s *service) IKMSummary(ctx context.Context, from, to time.Time, unitID int64) (*IKMSummary, error) {
	rows, err := s.repo.SurveyAnswers(ctx, from, to, unitID)
	if err != nil {
		return nil, err
	}
	sums := map[string]int{}
	counts := map[string]int{}
	for _, raw := range rows {
		var a map[string]int
		if json.Unmarshal([]byte(raw), &a) != nil {
			continue
		}
		for k, v := range a {
			if v >= 1 && v <= 4 {
				sums[k] += v
				counts[k]++
			}
		}
	}
	out := &IKMSummary{DateFrom: response.DateString(from), DateTo: response.DateString(to), Respondents: len(rows), Elements: []ElementScore{}}
	total := 0.0
	n := 0
	for _, e := range IKMElements {
		es := ElementScore{Code: e.Code, Label: e.Label}
		if counts[e.Code] > 0 {
			es.NRR = round2(float64(sums[e.Code]) / float64(counts[e.Code]))
			es.Convert = round2(es.NRR * 25)
			total += float64(sums[e.Code]) / float64(counts[e.Code])
			n++
		}
		out.Elements = append(out.Elements, es)
	}
	if n > 0 {
		out.IKM = round2(total / float64(len(IKMElements)) * 25)
	}
	out.Grade, out.GradeLabel = ikmGrade(out.IKM)
	return out, nil
}

// ================================================================ Pengingat kontrol

func toReminderResponse(r *reminderRow) ReminderResponse {
	return ReminderResponse{ID: r.ID, PatientID: r.PatientID, PatientName: r.PatientName, MedicalRecordNo: r.MedicalRecordNo, Phone: r.Phone,
		RegistrationID: r.RegistrationID, PolyclinicID: r.PolyclinicID, PolyclinicName: r.PolyclinicName, DoctorID: r.DoctorID,
		DoctorName: r.DoctorName, ControlDate: response.DateString(r.ControlDate), RemindAt: r.RemindAt, Channel: r.Channel,
		Status: r.Status, SentAt: r.SentAt}
}

func (s *service) reminder(ctx context.Context, id int64) (*ReminderResponse, error) {
	r, err := s.repo.GetReminderRow(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toReminderResponse(r)
	return &out, nil
}

func (s *service) ListReminders(ctx context.Context, q ReminderQuery) ([]ReminderResponse, int64, error) {
	rows, total, err := s.repo.ListReminders(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ReminderResponse, len(rows))
	for i := range rows {
		out[i] = toReminderResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) CreateReminder(ctx context.Context, req ReminderRequest) (*ReminderResponse, error) {
	date, err := response.ParseDate("control_date", req.ControlDate)
	if err != nil {
		return nil, err
	}
	if !date.After(response.Today()) {
		return nil, response.Unprocessable("Tanggal kontrol harus setelah hari ini", map[string]string{"control_date": "Tidak valid"})
	}
	// Default: H-1 pukul 08:00.
	remind := time.Date(date.Year(), date.Month(), date.Day()-1, 8, 0, 0, 0, time.Local)
	if req.RemindAt != nil && strings.TrimSpace(*req.RemindAt) != "" {
		raw := strings.TrimSpace(*req.RemindAt)
		var parsed time.Time
		var perr error
		if parsed, perr = time.Parse(time.RFC3339, raw); perr != nil {
			parsed, perr = time.ParseInLocation("2006-01-02T15:04", raw, time.Local)
		}
		if perr != nil {
			return nil, response.Unprocessable("Format waktu pengingat tidak valid", map[string]string{"remind_at": "Format YYYY-MM-DDTHH:MM"})
		}
		remind = parsed
	}
	if remind.Before(time.Now()) {
		return nil, response.Unprocessable("Waktu pengingat sudah lewat", map[string]string{"remind_at": "Harus di masa depan"})
	}
	if !remind.Before(date.AddDate(0, 0, 1)) {
		return nil, response.Unprocessable("Waktu pengingat setelah tanggal kontrol", map[string]string{"remind_at": "Harus sebelum/pada tanggal kontrol"})
	}
	ok, err := s.repo.PatientExists(ctx, req.PatientID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, response.Unprocessable("Pasien tidak ditemukan", map[string]string{"patient_id": "Tidak ditemukan"})
	}
	if req.RegistrationID != nil {
		pid, err := s.repo.RegistrationOf(ctx, *req.RegistrationID)
		if err != nil || pid != req.PatientID {
			return nil, response.Unprocessable("Registrasi tidak sesuai pasien", map[string]string{"registration_id": "Tidak sesuai"})
		}
	}
	rm := &Reminder{PatientID: req.PatientID, RegistrationID: req.RegistrationID, PolyclinicID: req.PolyclinicID, DoctorID: req.DoctorID,
		ControlDate: date, RemindAt: remind, Channel: req.Channel, Status: "TERJADWAL"}
	if err := s.repo.CreateReminder(ctx, rm); err != nil {
		return nil, err
	}
	return s.reminder(ctx, rm.ID)
}

func (s *service) SetReminderStatus(ctx context.Context, id int64, status string) (*ReminderResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		rm, err := repo.GetReminder(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		switch status {
		case "DIBATALKAN":
			if rm.Status != "TERJADWAL" && rm.Status != "GAGAL" {
				return response.Conflict("Pengingat berstatus " + rm.Status + " tidak dapat dibatalkan")
			}
		case "TERJADWAL":
			if rm.Status != "GAGAL" {
				return response.Conflict("Hanya pengingat GAGAL yang dapat dijadwalkan ulang")
			}
		case "HADIR":
			if rm.Status == "DIBATALKAN" {
				return response.Conflict("Pengingat sudah dibatalkan")
			}
		}
		return repo.UpdateReminder(ctx, id, map[string]any{"status": status})
	})
	if err != nil {
		return nil, err
	}
	return s.reminder(ctx, id)
}

func (s *service) LookupUsers(ctx context.Context, search string) ([]UserLookup, error) {
	rows, err := s.repo.LookupUsers(ctx, strings.TrimSpace(search), 20)
	if rows == nil {
		rows = []UserLookup{}
	}
	return rows, err
}

func (s *service) LookupUnits(ctx context.Context, search string) ([]UnitLookup, error) {
	rows, err := s.repo.LookupUnits(ctx, strings.TrimSpace(search), 50)
	if rows == nil {
		rows = []UnitLookup{}
	}
	return rows, err
}

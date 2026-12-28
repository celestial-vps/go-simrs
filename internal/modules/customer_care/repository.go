package customer_care

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul customer_care.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	ListComplaints(ctx context.Context, q ComplaintQuery) ([]complaintRow, int64, error)
	GetComplaintRow(ctx context.Context, id int64) (*complaintRow, error)
	GetComplaint(ctx context.Context, id int64, lock bool) (*Complaint, error)
	CreateComplaint(ctx context.Context, c *Complaint) error
	UpdateComplaint(ctx context.Context, id int64, fields map[string]any) error
	DeleteComplaint(ctx context.Context, id int64) error
	ComplaintSummary(ctx context.Context, from, to time.Time) (*ComplaintSummary, error)

	ListSurveys(ctx context.Context, from, to time.Time, unitID int64, page, perPage int) ([]surveyRow, int64, error)
	CreateSurvey(ctx context.Context, s *Survey) error
	SurveyAnswers(ctx context.Context, from, to time.Time, unitID int64) ([]string, error)

	ListReminders(ctx context.Context, q ReminderQuery) ([]reminderRow, int64, error)
	GetReminder(ctx context.Context, id int64, lock bool) (*Reminder, error)
	GetReminderRow(ctx context.Context, id int64) (*reminderRow, error)
	CreateReminder(ctx context.Context, r *Reminder) error
	UpdateReminder(ctx context.Context, id int64, fields map[string]any) error

	PatientExists(ctx context.Context, id int64) (bool, error)
	UnitExists(ctx context.Context, id int64) (bool, error)
	UserActive(ctx context.Context, id int64) (bool, error)
	RegistrationOf(ctx context.Context, id int64) (int64, error)
	LookupUsers(ctx context.Context, search string, limit int) ([]UserLookup, error)
	LookupUnits(ctx context.Context, search string, limit int) ([]UnitLookup, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func day(t time.Time) string { return t.Format("2006-01-02") }

// ---------------------------------------------------------------- Pengaduan

func (r *repository) complaintBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("complaint_tickets c").
		Select(`c.*, p.full_name AS patient_name, p.medical_record_no, u.name AS unit_name, us.full_name AS assignee_name`).
		Joins("LEFT JOIN patients p ON p.id = c.patient_id").
		Joins("LEFT JOIN units u ON u.id = c.unit_id").
		Joins("LEFT JOIN users us ON us.id = c.assigned_to").
		Where("c.deleted_at IS NULL")
}

func (r *repository) ListComplaints(ctx context.Context, q ComplaintQuery) ([]complaintRow, int64, error) {
	tx := r.complaintBase(ctx)
	if q.Status != "" {
		tx = tx.Where("c.status = ?", q.Status)
	}
	if q.Severity != "" {
		tx = tx.Where("c.severity = ?", q.Severity)
	}
	if q.Category != "" {
		tx = tx.Where("c.category = ?", q.Category)
	}
	if q.UnitID > 0 {
		tx = tx.Where("c.unit_id = ?", q.UnitID)
	}
	if q.Overdue {
		tx = tx.Where("c.status IN ('BARU','DIPROSES','DIESKALASI') AND c.due_at < now()")
	}
	if q.DateFrom != nil {
		tx = tx.Where("c.created_at >= ?::date", day(*q.DateFrom))
	}
	if q.DateTo != nil {
		tx = tx.Where("c.created_at < (?::date + 1)", day(*q.DateTo))
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where(`lower(c.ticket_no) LIKE ? OR lower(c.description) LIKE ? OR lower(coalesce(c.reporter_name, p.full_name, '')) LIKE ?
			OR coalesce(p.medical_record_no,'') LIKE ?`, like, like, like, like)
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []complaintRow
	err := tx.Order(`CASE c.status WHEN 'BARU' THEN 0 WHEN 'DIESKALASI' THEN 1 WHEN 'DIPROSES' THEN 2 ELSE 3 END,
		CASE c.severity WHEN 'KRITIS' THEN 0 WHEN 'TINGGI' THEN 1 WHEN 'SEDANG' THEN 2 ELSE 3 END, c.due_at NULLS LAST, c.id DESC`).
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) GetComplaintRow(ctx context.Context, id int64) (*complaintRow, error) {
	var rows []complaintRow
	if err := r.complaintBase(ctx).Where("c.id = ?", id).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetComplaint(ctx context.Context, id int64, lock bool) (*Complaint, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var c Complaint
	if err := tx.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) CreateComplaint(ctx context.Context, c *Complaint) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *repository) UpdateComplaint(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Complaint{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) DeleteComplaint(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Complaint{}, id).Error
}

func (r *repository) ComplaintSummary(ctx context.Context, from, to time.Time) (*ComplaintSummary, error) {
	out := &ComplaintSummary{ByStatus: map[string]int{}, BySeverity: map[string]int{}}
	type kv struct {
		K string
		N int
	}
	scope := func() *gorm.DB {
		return r.db.WithContext(ctx).Table("complaint_tickets").
			Where("deleted_at IS NULL AND created_at >= ?::date AND created_at < (?::date + 1)", day(from), day(to))
	}
	var byStatus, bySeverity []kv
	if err := scope().Select("status AS k, count(*) AS n").Group("status").Scan(&byStatus).Error; err != nil {
		return nil, err
	}
	if err := scope().Select("severity AS k, count(*) AS n").Group("severity").Scan(&bySeverity).Error; err != nil {
		return nil, err
	}
	for _, s := range []string{"BARU", "DIPROSES", "SELESAI", "DITUTUP", "DIESKALASI"} {
		out.ByStatus[s] = 0
	}
	for _, s := range []string{"RENDAH", "SEDANG", "TINGGI", "KRITIS"} {
		out.BySeverity[s] = 0
	}
	for _, v := range byStatus {
		out.ByStatus[v.K] = v.N
	}
	for _, v := range bySeverity {
		out.BySeverity[v.K] = v.N
	}
	var agg struct {
		Overdue       int
		AvgResolve    *float64
		AvgResponse   *float64
		Resolved      int
		ResolvedInSLA int
	}
	err := scope().Select(`
		count(*) FILTER (WHERE status IN ('BARU','DIPROSES','DIESKALASI') AND due_at < now()) AS overdue,
		avg(extract(epoch FROM resolved_at - created_at) / 3600) FILTER (WHERE resolved_at IS NOT NULL) AS avg_resolve,
		avg(extract(epoch FROM first_response_at - created_at) / 3600) FILTER (WHERE first_response_at IS NOT NULL) AS avg_response,
		count(*) FILTER (WHERE resolved_at IS NOT NULL) AS resolved,
		count(*) FILTER (WHERE resolved_at IS NOT NULL AND (due_at IS NULL OR resolved_at <= due_at)) AS resolved_in_sla`).
		Scan(&agg).Error
	if err != nil {
		return nil, err
	}
	out.Overdue = agg.Overdue
	if agg.AvgResolve != nil {
		out.AvgResolveHours = round2(*agg.AvgResolve)
	}
	if agg.AvgResponse != nil {
		out.AvgResponseHours = round2(*agg.AvgResponse)
	}
	if agg.Resolved > 0 {
		out.SLACompliancePct = round2(float64(agg.ResolvedInSLA) / float64(agg.Resolved) * 100)
	}
	return out, nil
}

// ---------------------------------------------------------------- Survei IKM

func (r *repository) surveyScope(ctx context.Context, from, to time.Time, unitID int64) *gorm.DB {
	tx := r.db.WithContext(ctx).Table("ikm_surveys s").Where("s.survey_date BETWEEN ? AND ?", day(from), day(to))
	if unitID > 0 {
		tx = tx.Where("s.unit_id = ?", unitID)
	}
	return tx
}

func (r *repository) ListSurveys(ctx context.Context, from, to time.Time, unitID int64, page, perPage int) ([]surveyRow, int64, error) {
	var total int64
	if err := r.surveyScope(ctx, from, to, unitID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []surveyRow
	err := r.surveyScope(ctx, from, to, unitID).
		Select("s.*, p.full_name AS patient_name, u.name AS unit_name").
		Joins("LEFT JOIN patients p ON p.id = s.patient_id").
		Joins("LEFT JOIN units u ON u.id = s.unit_id").
		Order("s.survey_date DESC, s.id DESC").Limit(perPage).Offset((page - 1) * perPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) CreateSurvey(ctx context.Context, s *Survey) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *repository) SurveyAnswers(ctx context.Context, from, to time.Time, unitID int64) ([]string, error) {
	var rows []string
	err := r.surveyScope(ctx, from, to, unitID).Select("s.answers::text").Scan(&rows).Error
	return rows, err
}

// ---------------------------------------------------------------- Pengingat kontrol

func (r *repository) reminderBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("control_reminders cr").
		Select(`cr.*, p.full_name AS patient_name, p.medical_record_no, coalesce(p.whatsapp_no, p.phone) AS phone,
			pl.name AS polyclinic_name, NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS doctor_name`).
		Joins("JOIN patients p ON p.id = cr.patient_id").
		Joins("LEFT JOIN polyclinics pl ON pl.id = cr.polyclinic_id").
		Joins("LEFT JOIN doctors d ON d.id = cr.doctor_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id")
}

func (r *repository) ListReminders(ctx context.Context, q ReminderQuery) ([]reminderRow, int64, error) {
	tx := r.reminderBase(ctx).Where("cr.control_date BETWEEN ? AND ?", day(q.DateFrom), day(q.DateTo))
	if q.Status != "" {
		tx = tx.Where("cr.status = ?", q.Status)
	}
	if q.PatientID > 0 {
		tx = tx.Where("cr.patient_id = ?", q.PatientID)
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []reminderRow
	err := tx.Order("cr.control_date, cr.remind_at").Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) GetReminder(ctx context.Context, id int64, lock bool) (*Reminder, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var rm Reminder
	if err := tx.First(&rm, id).Error; err != nil {
		return nil, err
	}
	return &rm, nil
}

func (r *repository) GetReminderRow(ctx context.Context, id int64) (*reminderRow, error) {
	var rows []reminderRow
	if err := r.reminderBase(ctx).Where("cr.id = ?", id).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) CreateReminder(ctx context.Context, rm *Reminder) error {
	return r.db.WithContext(ctx).Create(rm).Error
}

func (r *repository) UpdateReminder(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Reminder{}).Where("id = ?", id).Updates(fields).Error
}

// ---------------------------------------------------------------- Referensi

func (r *repository) exists(ctx context.Context, table, where string, args ...any) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table(table).Where(where, args...).Count(&n).Error
	return n > 0, err
}

func (r *repository) PatientExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, "patients", "id = ? AND deleted_at IS NULL", id)
}

func (r *repository) UnitExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, "units", "id = ? AND deleted_at IS NULL", id)
}

func (r *repository) UserActive(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, "users", "id = ? AND deleted_at IS NULL AND is_active", id)
}

// RegistrationOf mengembalikan patient_id pemilik registrasi.
func (r *repository) RegistrationOf(ctx context.Context, id int64) (int64, error) {
	var rows []int64
	if err := r.db.WithContext(ctx).Raw("SELECT patient_id FROM registrations WHERE id = ? AND deleted_at IS NULL", id).Scan(&rows).Error; err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, gorm.ErrRecordNotFound
	}
	return rows[0], nil
}

func (r *repository) LookupUsers(ctx context.Context, search string, limit int) ([]UserLookup, error) {
	tx := r.db.WithContext(ctx).Table("users").Select("id, username, full_name").Where("deleted_at IS NULL AND is_active")
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(full_name) LIKE ? OR lower(username) LIKE ?", like, like)
	}
	var rows []UserLookup
	err := tx.Order("full_name").Limit(limit).Scan(&rows).Error
	return rows, err
}

func (r *repository) LookupUnits(ctx context.Context, search string, limit int) ([]UnitLookup, error) {
	tx := r.db.WithContext(ctx).Table("units").Select("id, code, name").Where("deleted_at IS NULL AND is_active")
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(name) LIKE ? OR lower(code) LIKE ?", like, like)
	}
	var rows []UnitLookup
	err := tx.Order("name").Limit(limit).Scan(&rows).Error
	return rows, err
}

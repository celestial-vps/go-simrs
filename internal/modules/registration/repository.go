package registration

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul registration.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	List(ctx context.Context, q ListQuery) ([]registrationRow, int64, error)
	GetRow(ctx context.Context, id int64) (*registrationRow, error)
	Get(ctx context.Context, id int64, lock bool) (*Registration, error)
	Create(ctx context.Context, r *Registration) error
	Update(ctx context.Context, id int64, fields map[string]any) error
	ActiveSameDay(ctx context.Context, patientID int64, visitType string, polyclinicID *int64, on time.Time) (*Registration, error)
	CountByPatient(ctx context.Context, patientID int64) (int64, error)

	LockPatient(ctx context.Context, id int64) (*patientRef, error)
	GetPayer(ctx context.Context, id int64) (*payerRef, error)
	PrimaryMemberClass(ctx context.Context, patientID, payerID int64) (*string, error)
	LockBooking(ctx context.Context, id int64) (*bookingRef, error)
	UpdateBooking(ctx context.Context, id int64, fields map[string]any) error
	CompleteAdmisiTicket(ctx context.Context, ticketID, registrationID, patientID int64) (int64, error)
	CancelOpenTickets(ctx context.Context, registrationID int64) error
	PolyclinicExists(ctx context.Context, id int64) (bool, error)
	DoctorExists(ctx context.Context, id int64) (bool, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func day(t time.Time) string { return t.Format("2006-01-02") }

func (r *repository) base(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("registrations r").
		Select(`r.*, p.medical_record_no, p.full_name AS patient_name, p.gender AS patient_gender, p.birth_date AS patient_birth,
			pl.name AS polyclinic_name, NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS doctor_name,
			py.name AS payer_name, b.booking_code, pr.registration_no AS parent_no`).
		Joins("JOIN patients p ON p.id = r.patient_id").
		Joins("JOIN payers py ON py.id = r.payer_id").
		Joins("LEFT JOIN polyclinics pl ON pl.id = r.polyclinic_id").
		Joins("LEFT JOIN doctors d ON d.id = r.doctor_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Joins("LEFT JOIN bookings b ON b.id = r.booking_id").
		Joins("LEFT JOIN registrations pr ON pr.id = r.parent_registration_id").
		Where("r.deleted_at IS NULL")
}

func (r *repository) List(ctx context.Context, q ListQuery) ([]registrationRow, int64, error) {
	tx := r.base(ctx).Where("r.registration_at >= ?::date AND r.registration_at < (?::date + 1)", day(q.DateFrom), day(q.DateTo))
	if q.VisitType != "" {
		tx = tx.Where("r.visit_type = ?", q.VisitType)
	}
	if q.PolyclinicID > 0 {
		tx = tx.Where("r.polyclinic_id = ?", q.PolyclinicID)
	}
	if q.DoctorID > 0 {
		tx = tx.Where("r.doctor_id = ?", q.DoctorID)
	}
	if q.PatientID > 0 {
		tx = tx.Where("r.patient_id = ?", q.PatientID)
	}
	if q.PayerID > 0 {
		tx = tx.Where("r.payer_id = ?", q.PayerID)
	}
	if q.Status != "" {
		tx = tx.Where("r.status = ?", q.Status)
	}
	if q.ActiveOnly {
		tx = tx.Where("r.status NOT IN ('SELESAI','BATAL','PULANG')")
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(r.registration_no) LIKE ? OR lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR coalesce(r.sep_no,'') LIKE ?",
			like, like, like, like)
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []registrationRow
	err := tx.Order("r.registration_at DESC").Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) GetRow(ctx context.Context, id int64) (*registrationRow, error) {
	var rows []registrationRow
	if err := r.base(ctx).Where("r.id = ?", id).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) Get(ctx context.Context, id int64, lock bool) (*Registration, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var reg Registration
	if err := tx.First(&reg, id).Error; err != nil {
		return nil, err
	}
	return &reg, nil
}

func (r *repository) Create(ctx context.Context, reg *Registration) error {
	return r.db.WithContext(ctx).Create(reg).Error
}

func (r *repository) Update(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&Registration{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) ActiveSameDay(ctx context.Context, patientID int64, visitType string, polyclinicID *int64, on time.Time) (*Registration, error) {
	tx := r.db.WithContext(ctx).
		Where("patient_id = ? AND visit_type = ? AND status NOT IN ('SELESAI','BATAL','PULANG')", patientID, visitType).
		Where("registration_at >= ?::date AND registration_at < (?::date + 1)", day(on), day(on))
	if polyclinicID != nil {
		tx = tx.Where("polyclinic_id = ?", *polyclinicID)
	}
	var reg Registration
	if err := tx.First(&reg).Error; err != nil {
		return nil, err
	}
	return &reg, nil
}

func (r *repository) CountByPatient(ctx context.Context, patientID int64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Registration{}).Where("patient_id = ? AND status <> 'BATAL'", patientID).Count(&n).Error
	return n, err
}

// LockPatient mengunci baris pasien agar dua registrasi bersamaan untuk pasien yang sama diproses berurutan.
func (r *repository) LockPatient(ctx context.Context, id int64) (*patientRef, error) {
	var rows []patientRef
	err := r.db.WithContext(ctx).Raw(`SELECT id, medical_record_no, full_name, bpjs_card_no, status, is_deceased, birth_date
		FROM patients WHERE id = ? AND deleted_at IS NULL FOR UPDATE`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetPayer(ctx context.Context, id int64) (*payerRef, error) {
	var rows []payerRef
	err := r.db.WithContext(ctx).Raw(`SELECT id, name, payer_type FROM payers WHERE id = ? AND deleted_at IS NULL AND is_active`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) PrimaryMemberClass(ctx context.Context, patientID, payerID int64) (*string, error) {
	var rows []struct{ MemberClass *string }
	err := r.db.WithContext(ctx).Raw(`
		SELECT member_class FROM patient_insurances
		WHERE patient_id = ? AND payer_id = ? AND is_active AND deleted_at IS NULL
		  AND (valid_from IS NULL OR valid_from <= CURRENT_DATE) AND (valid_to IS NULL OR valid_to >= CURRENT_DATE)
		ORDER BY is_primary DESC, id DESC LIMIT 1`, patientID, payerID).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0].MemberClass, nil
}

func (r *repository) LockBooking(ctx context.Context, id int64) (*bookingRef, error) {
	var rows []bookingRef
	err := r.db.WithContext(ctx).Raw(`SELECT id, patient_id, polyclinic_id, doctor_id, schedule_id, booking_date, payer_id, payer_type, status,
			bpjs_referral_no, bpjs_control_letter_no
		FROM bookings WHERE id = ? AND deleted_at IS NULL FOR UPDATE`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) UpdateBooking(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Table("bookings").Where("id = ?", id).Updates(fields).Error
}

func (r *repository) CompleteAdmisiTicket(ctx context.Context, ticketID, registrationID, patientID int64) (int64, error) {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE queue_tickets
		   SET status = 'SELESAI', finished_at = now(), served_at = coalesce(served_at, now()), registration_id = ?, patient_id = ?
		 WHERE id = ? AND stage = 'ADMISI' AND status IN ('MENUNGGU','DIPANGGIL','DILAYANI') AND queue_date = CURRENT_DATE`,
		registrationID, patientID, ticketID)
	return res.RowsAffected, res.Error
}

func (r *repository) CancelOpenTickets(ctx context.Context, registrationID int64) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE queue_tickets SET status = 'BATAL', finished_at = now()
		 WHERE registration_id = ? AND status IN ('MENUNGGU','DIPANGGIL','DILEWATI')`, registrationID).Error
}

func (r *repository) PolyclinicExists(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("polyclinics").Where("id = ? AND deleted_at IS NULL AND is_active", id).Count(&n).Error
	return n > 0, err
}

func (r *repository) DoctorExists(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("doctors").Where("id = ? AND deleted_at IS NULL", id).Count(&n).Error
	return n > 0, err
}

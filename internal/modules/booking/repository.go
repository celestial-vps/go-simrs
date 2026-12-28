package booking

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul booking.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	List(ctx context.Context, q ListQuery) ([]bookingRow, int64, error)
	GetRow(ctx context.Context, id int64) (*bookingRow, error)
	GetRowByCode(ctx context.Context, code string) (*bookingRow, error)
	Get(ctx context.Context, id int64, lock bool) (*Booking, error)
	Create(ctx context.Context, b *Booking) error
	Update(ctx context.Context, id int64, fields map[string]any) error
	MarkNoShow(ctx context.Context, before time.Time) (int64, error)

	GetPatient(ctx context.Context, id int64) (*patientInfo, error)
	GetPayer(ctx context.Context, id int64) (*payerInfo, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func day(t time.Time) string { return t.Format("2006-01-02") }

func (r *repository) base(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("bookings b").
		Select(`b.*, p.full_name AS patient_name, p.medical_record_no, pl.name AS polyclinic_name,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS doctor_name,
			py.name AS payer_name, ds.start_time AS session_start, ds.end_time AS session_end`).
		Joins("LEFT JOIN patients p ON p.id = b.patient_id").
		Joins("JOIN polyclinics pl ON pl.id = b.polyclinic_id").
		Joins("LEFT JOIN doctors d ON d.id = b.doctor_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Joins("LEFT JOIN payers py ON py.id = b.payer_id").
		Joins("LEFT JOIN doctor_schedules ds ON ds.id = b.schedule_id").
		Where("b.deleted_at IS NULL")
}

func (r *repository) List(ctx context.Context, q ListQuery) ([]bookingRow, int64, error) {
	tx := r.base(ctx).Where("b.booking_date BETWEEN ? AND ?", day(q.DateFrom), day(q.DateTo))
	if q.PolyclinicID > 0 {
		tx = tx.Where("b.polyclinic_id = ?", q.PolyclinicID)
	}
	if q.DoctorID > 0 {
		tx = tx.Where("b.doctor_id = ?", q.DoctorID)
	}
	if q.PatientID > 0 {
		tx = tx.Where("b.patient_id = ?", q.PatientID)
	}
	if q.Status != "" {
		tx = tx.Where("b.status = ?", q.Status)
	}
	if q.Channel != "" {
		tx = tx.Where("b.channel = ?", q.Channel)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where(`lower(b.booking_code) LIKE ? OR lower(coalesce(p.full_name, b.guest_name, '')) LIKE ?
			OR coalesce(p.medical_record_no,'') LIKE ? OR coalesce(b.guest_phone,'') LIKE ? OR coalesce(b.guest_nik, p.nik, '') LIKE ?`,
			like, like, like, like, like)
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []bookingRow
	err := tx.Order("b.booking_date, pl.name, b.estimated_time NULLS LAST, b.id").
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) GetRow(ctx context.Context, id int64) (*bookingRow, error) {
	var rows []bookingRow
	if err := r.base(ctx).Where("b.id = ?", id).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetRowByCode(ctx context.Context, code string) (*bookingRow, error) {
	var rows []bookingRow
	if err := r.base(ctx).Where("upper(b.booking_code) = upper(?)", code).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) Get(ctx context.Context, id int64, lock bool) (*Booking, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var b Booking
	if err := tx.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repository) Create(ctx context.Context, b *Booking) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *repository) Update(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Booking{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) MarkNoShow(ctx context.Context, before time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Model(&Booking{}).
		Where("status = 'DIBOOKING' AND booking_date < ?", day(before)).
		Update("status", "TIDAK_HADIR")
	return res.RowsAffected, res.Error
}

func (r *repository) GetPatient(ctx context.Context, id int64) (*patientInfo, error) {
	var rows []patientInfo
	err := r.db.WithContext(ctx).Raw(`SELECT id, medical_record_no, full_name, bpjs_card_no, status, is_deceased
		FROM patients WHERE id = ? AND deleted_at IS NULL`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetPayer(ctx context.Context, id int64) (*payerInfo, error) {
	var rows []payerInfo
	err := r.db.WithContext(ctx).Raw(`SELECT id, name, payer_type FROM payers WHERE id = ? AND deleted_at IS NULL AND is_active`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

package doctor_schedule

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul doctor_schedule.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	ListSchedules(ctx context.Context, q ScheduleQuery) ([]Schedule, int64, error)
	GetSchedule(ctx context.Context, id int64, lock bool) (*Schedule, error)
	CreateSchedule(ctx context.Context, s *Schedule) error
	SaveSchedule(ctx context.Context, s *Schedule) error
	SoftDeleteSchedule(ctx context.Context, id int64) error
	OverlapExists(ctx context.Context, s *Schedule) (*Schedule, error)
	CountActiveBookings(ctx context.Context, scheduleID int64, from time.Time, onDate *time.Time) (int64, error)
	CountActiveBookingsForDoctor(ctx context.Context, doctorID int64, date time.Time) (int64, error)

	GetDoctor(ctx context.Context, id int64) (*Doctor, error)
	GetPolyclinic(ctx context.Context, id int64) (*Polyclinic, error)
	LookupDoctors(ctx context.Context, search string, polyclinicID int64, limit int) ([]Doctor, error)
	LookupPolyclinics(ctx context.Context, search string, limit int) ([]Polyclinic, error)

	SessionsOn(ctx context.Context, q AvailabilityQuery) ([]sessionRow, error)
	UsageOn(ctx context.Context, date time.Time, scheduleIDs []int64) ([]usageRow, error)
	ExceptionsOn(ctx context.Context, date time.Time, doctorIDs []int64) ([]ScheduleException, error)

	ListExceptions(ctx context.Context, from, to time.Time, doctorID int64, page, perPage int) ([]ScheduleException, int64, error)
	GetException(ctx context.Context, id int64) (*ScheduleException, error)
	CreateException(ctx context.Context, e *ScheduleException) error
	DeleteException(ctx context.Context, id int64) error
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func day(t time.Time) string { return t.Format("2006-01-02") }

func preloadSchedule(tx *gorm.DB) *gorm.DB {
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	return tx.Preload("Doctor", unscoped).Preload("Doctor.Employee").Preload("Polyclinic", unscoped)
}

// ---------------------------------------------------------------- Jadwal

func (r *repository) ListSchedules(ctx context.Context, q ScheduleQuery) ([]Schedule, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Schedule{}).
		Joins("JOIN doctors d ON d.id = doctor_schedules.doctor_id").
		Joins("JOIN employees e ON e.id = d.employee_id").
		Joins("JOIN polyclinics pl ON pl.id = doctor_schedules.polyclinic_id")
	if q.PolyclinicID > 0 {
		tx = tx.Where("doctor_schedules.polyclinic_id = ?", q.PolyclinicID)
	}
	if q.DoctorID > 0 {
		tx = tx.Where("doctor_schedules.doctor_id = ?", q.DoctorID)
	}
	if q.DayOfWeek > 0 {
		tx = tx.Where("doctor_schedules.day_of_week = ?", q.DayOfWeek)
	}
	if q.Active != nil {
		tx = tx.Where("doctor_schedules.is_active = ?", *q.Active)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(e.full_name) LIKE ? OR lower(pl.name) LIKE ?", like, like)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Schedule
	err := preloadSchedule(tx).Order("pl.name, doctor_schedules.day_of_week, doctor_schedules.start_time, e.full_name").
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetSchedule(ctx context.Context, id int64, lock bool) (*Schedule, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		if err := tx.Exec("SELECT id FROM doctor_schedules WHERE id = ? AND deleted_at IS NULL FOR UPDATE", id).Error; err != nil {
			return nil, err
		}
	}
	var s Schedule
	if err := preloadSchedule(tx).First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) CreateSchedule(ctx context.Context, s *Schedule) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(s).Error
}

func (r *repository) SaveSchedule(ctx context.Context, s *Schedule) error {
	return r.db.WithContext(ctx).Omit(clause.Associations, "created_at").Save(s).Error
}

func (r *repository) SoftDeleteSchedule(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Schedule{}, id).Error
}

// OverlapExists mencari jadwal aktif lain milik dokter yang sama pada hari yang sama dengan jam & masa berlaku beririsan.
func (r *repository) OverlapExists(ctx context.Context, s *Schedule) (*Schedule, error) {
	tx := r.db.WithContext(ctx).
		Where("doctor_id = ? AND day_of_week = ? AND id <> ? AND is_active", s.DoctorID, s.DayOfWeek, s.ID).
		Where("start_time < ?::time AND end_time > ?::time", string(s.EndTime), string(s.StartTime)).
		Where("(valid_to IS NULL OR valid_to >= ?::date)", day(s.ValidFrom))
	if s.ValidTo != nil {
		tx = tx.Where("valid_from <= ?::date", day(*s.ValidTo))
	}
	var other Schedule
	err := preloadSchedule(tx).First(&other).Error
	if err != nil {
		return nil, err
	}
	return &other, nil
}

func (r *repository) CountActiveBookings(ctx context.Context, scheduleID int64, from time.Time, onDate *time.Time) (int64, error) {
	tx := r.db.WithContext(ctx).Table("bookings").
		Where("schedule_id = ? AND deleted_at IS NULL AND status = 'DIBOOKING'", scheduleID)
	if onDate != nil {
		tx = tx.Where("booking_date = ?", day(*onDate))
	} else {
		tx = tx.Where("booking_date >= ?", day(from))
	}
	var n int64
	err := tx.Count(&n).Error
	return n, err
}

func (r *repository) CountActiveBookingsForDoctor(ctx context.Context, doctorID int64, date time.Time) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("bookings").
		Where("doctor_id = ? AND booking_date = ? AND deleted_at IS NULL AND status = 'DIBOOKING'", doctorID, day(date)).Count(&n).Error
	return n, err
}

// ---------------------------------------------------------------- Lookup

func (r *repository) GetDoctor(ctx context.Context, id int64) (*Doctor, error) {
	var d Doctor
	if err := r.db.WithContext(ctx).Preload("Employee").First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *repository) GetPolyclinic(ctx context.Context, id int64) (*Polyclinic, error) {
	var p Polyclinic
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) LookupDoctors(ctx context.Context, search string, polyclinicID int64, limit int) ([]Doctor, error) {
	tx := r.db.WithContext(ctx).Model(&Doctor{}).
		Joins("JOIN employees e ON e.id = doctors.employee_id AND e.deleted_at IS NULL AND e.status IN ('AKTIF','CUTI')")
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(e.full_name) LIKE ? OR lower(e.employee_no) LIKE ? OR lower(coalesce(e.specialization,'')) LIKE ?", like, like, like)
	}
	if polyclinicID > 0 {
		tx = tx.Where(`doctors.main_polyclinic_id = ? OR EXISTS (SELECT 1 FROM doctor_schedules ds
			WHERE ds.doctor_id = doctors.id AND ds.polyclinic_id = ? AND ds.deleted_at IS NULL)`, polyclinicID, polyclinicID)
	}
	var rows []Doctor
	err := tx.Preload("Employee").Order("e.full_name").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) LookupPolyclinics(ctx context.Context, search string, limit int) ([]Polyclinic, error) {
	tx := r.db.WithContext(ctx).Where("is_active")
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(name) LIKE ? OR lower(code) LIKE ?", like, like)
	}
	var rows []Polyclinic
	err := tx.Order("name").Limit(limit).Find(&rows).Error
	return rows, err
}

// ---------------------------------------------------------------- Ketersediaan

func (r *repository) SessionsOn(ctx context.Context, q AvailabilityQuery) ([]sessionRow, error) {
	dow := int(q.Date.Weekday())
	if dow == 0 {
		dow = 7
	}
	d := day(q.Date)
	tx := r.db.WithContext(ctx).Table("doctor_schedules ds").
		Select(`ds.id, ds.doctor_id, d.employee_id,
			trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)) AS doctor_name,
			ds.polyclinic_id, pl.name AS polyclinic_name, pl.queue_cluster, pl.avg_service_minutes,
			ds.session_no, ds.start_time, ds.end_time, ds.quota_jkn, ds.quota_general, ds.quota_insurance,
			ds.quota_online_pct, ds.room_name, fn_employee_can_practice(d.employee_id, ?::date) AS can_practice`, d).
		Joins("JOIN doctors d ON d.id = ds.doctor_id AND d.deleted_at IS NULL").
		Joins("JOIN employees e ON e.id = d.employee_id").
		Joins("JOIN polyclinics pl ON pl.id = ds.polyclinic_id AND pl.deleted_at IS NULL AND pl.is_active").
		Where("ds.deleted_at IS NULL AND ds.is_active AND ds.day_of_week = ?", dow).
		Where("ds.valid_from <= ?::date AND (ds.valid_to IS NULL OR ds.valid_to >= ?::date)", d, d)
	if q.ScheduleID > 0 {
		tx = tx.Where("ds.id = ?", q.ScheduleID)
	}
	if q.PolyclinicID > 0 {
		tx = tx.Where("ds.polyclinic_id = ?", q.PolyclinicID)
	}
	if q.DoctorID > 0 {
		tx = tx.Where("ds.doctor_id = ?", q.DoctorID)
	}
	var rows []sessionRow
	err := tx.Order("pl.name, ds.start_time, doctor_name").Scan(&rows).Error
	return rows, err
}

// UsageOn menghitung kuota terpakai: booking aktif/selesai + registrasi langsung (tanpa booking) yang tidak batal.
func (r *repository) UsageOn(ctx context.Context, date time.Time, scheduleIDs []int64) ([]usageRow, error) {
	if len(scheduleIDs) == 0 {
		return nil, nil
	}
	d := day(date)
	var rows []usageRow
	err := r.db.WithContext(ctx).Raw(`
		WITH x AS (
			SELECT b.schedule_id, b.payer_type, (b.channel <> 'ONSITE') AS online
			FROM bookings b
			WHERE b.deleted_at IS NULL AND b.booking_date = ?::date AND b.schedule_id IN ?
			  AND b.status IN ('DIBOOKING','CHECK_IN','SELESAI')
			UNION ALL
			SELECT r.schedule_id, r.payer_type, FALSE
			FROM registrations r
			WHERE r.deleted_at IS NULL AND r.booking_id IS NULL AND r.schedule_id IN ?
			  AND r.registration_at >= ?::date AND r.registration_at < (?::date + 1) AND r.status <> 'BATAL'
		)
		SELECT schedule_id,
		       CASE WHEN payer_type = 'BPJS' THEN 'JKN'
		            WHEN payer_type IN ('ASURANSI','KORPORAT','TPA') THEN 'ASURANSI'
		            ELSE 'UMUM' END AS category,
		       count(*) AS total,
		       count(*) FILTER (WHERE online) AS online
		FROM x
		GROUP BY 1, 2`, d, scheduleIDs, scheduleIDs, d, d).Scan(&rows).Error
	return rows, err
}

func (r *repository) ExceptionsOn(ctx context.Context, date time.Time, doctorIDs []int64) ([]ScheduleException, error) {
	if len(doctorIDs) == 0 {
		return nil, nil
	}
	var rows []ScheduleException
	err := r.db.WithContext(ctx).Preload("Replacement").Preload("Replacement.Employee").
		Where("exception_date = ? AND doctor_id IN ?", day(date), doctorIDs).Order("id").Find(&rows).Error
	return rows, err
}

// ---------------------------------------------------------------- Pengecualian

func (r *repository) ListExceptions(ctx context.Context, from, to time.Time, doctorID int64, page, perPage int) ([]ScheduleException, int64, error) {
	tx := r.db.WithContext(ctx).Model(&ScheduleException{}).Where("exception_date BETWEEN ? AND ?", day(from), day(to))
	if doctorID > 0 {
		tx = tx.Where("doctor_id = ? OR replacement_doctor_id = ?", doctorID, doctorID)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	var rows []ScheduleException
	err := tx.Preload("Doctor", unscoped).Preload("Doctor.Employee").Preload("Replacement", unscoped).Preload("Replacement.Employee").
		Preload("Schedule", unscoped).Preload("Schedule.Polyclinic", unscoped).
		Order("exception_date, id").Limit(perPage).Offset((page - 1) * perPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetException(ctx context.Context, id int64) (*ScheduleException, error) {
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	var e ScheduleException
	err := r.db.WithContext(ctx).Preload("Doctor", unscoped).Preload("Doctor.Employee").Preload("Replacement", unscoped).
		Preload("Replacement.Employee").Preload("Schedule", unscoped).Preload("Schedule.Polyclinic", unscoped).First(&e, id).Error
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *repository) CreateException(ctx context.Context, e *ScheduleException) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(e).Error
}

func (r *repository) DeleteException(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&ScheduleException{}, id).Error
}

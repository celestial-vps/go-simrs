package hris_shift

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul hris_shift.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	ListPatterns(ctx context.Context, activeOnly bool) ([]ShiftPattern, error)
	GetPattern(ctx context.Context, id int64) (*ShiftPattern, error)
	PatternCodeExists(ctx context.Context, code string, exceptID int64) (bool, error)
	CreatePattern(ctx context.Context, p *ShiftPattern) error
	SavePattern(ctx context.Context, p *ShiftPattern) error
	SoftDeletePattern(ctx context.Context, id int64) error
	CountFutureShiftsByPattern(ctx context.Context, patternID int64) (int64, error)

	ListShifts(ctx context.Context, q RosterQuery) ([]EmployeeShift, int64, error)
	GetShift(ctx context.Context, id int64, lock bool) (*EmployeeShift, error)
	ShiftsAround(ctx context.Context, employeeID int64, from, to time.Time) ([]EmployeeShift, error)
	ShiftExists(ctx context.Context, employeeID int64, date time.Time, patternID int64, exclude []int64) (bool, error)
	CreateShift(ctx context.Context, s *EmployeeShift) error
	CreateShifts(ctx context.Context, rows []EmployeeShift) error
	UpdateShift(ctx context.Context, id int64, fields map[string]any) error
	SoftDeleteShift(ctx context.Context, id int64) error
	RestoreShiftWithEmployee(ctx context.Context, id, employeeID int64, note string) error

	GetEmployee(ctx context.Context, id int64) (*Employee, error)
	OnApprovedLeave(ctx context.Context, employeeID int64, date time.Time) (bool, error)
	UnitExists(ctx context.Context, id int64) (bool, error)

	ListAttendances(ctx context.Context, q AttendanceQuery) ([]Attendance, int64, error)
	GetAttendance(ctx context.Context, id int64) (*Attendance, error)
	FindAttendance(ctx context.Context, employeeID int64, date time.Time, shiftID *int64) (*Attendance, error)
	OpenAttendance(ctx context.Context, employeeID int64) (*Attendance, error)
	HasAttendanceForShift(ctx context.Context, shiftID int64) (bool, error)
	CreateAttendance(ctx context.Context, a *Attendance) error
	SaveAttendance(ctx context.Context, a *Attendance) error

	ListSwaps(ctx context.Context, status string, employeeID int64, page, perPage int) ([]ShiftSwapRequest, int64, error)
	GetSwap(ctx context.Context, id int64, lock bool) (*ShiftSwapRequest, error)
	GetSwapDetail(ctx context.Context, id int64) (*ShiftSwapRequest, error)
	PendingSwapForShift(ctx context.Context, shiftID int64) (bool, error)
	CreateSwap(ctx context.Context, s *ShiftSwapRequest) error
	UpdateSwap(ctx context.Context, id int64, fields map[string]any) error
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func day(t time.Time) string { return t.Format("2006-01-02") }

// ---------------------------------------------------------------- Pola

func (r *repository) ListPatterns(ctx context.Context, activeOnly bool) ([]ShiftPattern, error) {
	tx := r.db.WithContext(ctx)
	if activeOnly {
		tx = tx.Where("is_active")
	}
	var rows []ShiftPattern
	err := tx.Order("start_time, code").Find(&rows).Error
	return rows, err
}

func (r *repository) GetPattern(ctx context.Context, id int64) (*ShiftPattern, error) {
	var p ShiftPattern
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) PatternCodeExists(ctx context.Context, code string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&ShiftPattern{}).Where("code = ? AND id <> ?", code, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CreatePattern(ctx context.Context, p *ShiftPattern) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *repository) SavePattern(ctx context.Context, p *ShiftPattern) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(p).Error
}

func (r *repository) SoftDeletePattern(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&ShiftPattern{}, id).Error
}

func (r *repository) CountFutureShiftsByPattern(ctx context.Context, patternID int64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&EmployeeShift{}).
		Where("shift_pattern_id = ? AND shift_date >= CURRENT_DATE AND status = 'TERJADWAL'", patternID).Count(&n).Error
	return n, err
}

// ---------------------------------------------------------------- Roster

func (r *repository) ListShifts(ctx context.Context, q RosterQuery) ([]EmployeeShift, int64, error) {
	tx := r.db.WithContext(ctx).Model(&EmployeeShift{}).
		Joins("JOIN employees e ON e.id = employee_shifts.employee_id AND e.deleted_at IS NULL").
		Where("employee_shifts.shift_date BETWEEN ? AND ?", day(q.DateFrom), day(q.DateTo))
	if q.EmployeeID > 0 {
		tx = tx.Where("employee_shifts.employee_id = ?", q.EmployeeID)
	}
	if q.UnitID > 0 {
		tx = tx.Where("employee_shifts.unit_id = ?", q.UnitID)
	}
	if q.PatternID > 0 {
		tx = tx.Where("employee_shifts.shift_pattern_id = ?", q.PatternID)
	}
	if q.Status != "" {
		tx = tx.Where("employee_shifts.status = ?", q.Status)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(e.full_name) LIKE ? OR lower(e.employee_no) LIKE ?", like, like)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []EmployeeShift
	err := tx.Preload("Employee").Preload("Pattern", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Unit").
		Order("employee_shifts.shift_date, e.full_name, employee_shifts.id").
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetShift(ctx context.Context, id int64, lock bool) (*EmployeeShift, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		// Kunci baris terlebih dahulu; preload relasi tidak perlu dikunci.
		if err := tx.Exec("SELECT id FROM employee_shifts WHERE id = ? AND deleted_at IS NULL FOR UPDATE", id).Error; err != nil {
			return nil, err
		}
	}
	var s EmployeeShift
	err := tx.Preload("Employee").Preload("Pattern", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Unit").First(&s, id).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) ShiftsAround(ctx context.Context, employeeID int64, from, to time.Time) ([]EmployeeShift, error) {
	var rows []EmployeeShift
	err := r.db.WithContext(ctx).Preload("Pattern", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Where("employee_id = ? AND shift_date BETWEEN ? AND ? AND status NOT IN ('DIBATALKAN','TUKAR')", employeeID, day(from), day(to)).
		Find(&rows).Error
	return rows, err
}

func (r *repository) ShiftExists(ctx context.Context, employeeID int64, date time.Time, patternID int64, exclude []int64) (bool, error) {
	tx := r.db.WithContext(ctx).Model(&EmployeeShift{}).
		Where("employee_id = ? AND shift_date = ? AND shift_pattern_id = ?", employeeID, day(date), patternID)
	if len(exclude) > 0 {
		tx = tx.Where("id NOT IN ?", exclude)
	}
	var n int64
	err := tx.Count(&n).Error
	return n > 0, err
}

func (r *repository) CreateShift(ctx context.Context, s *EmployeeShift) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(s).Error
}

func (r *repository) CreateShifts(ctx context.Context, rows []EmployeeShift) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Omit(clause.Associations).CreateInBatches(&rows, 500).Error
}

func (r *repository) UpdateShift(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&EmployeeShift{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) SoftDeleteShift(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&EmployeeShift{}, id).Error
}

// RestoreShiftWithEmployee memulihkan baris yang di-soft-delete sementara saat tukar shift dan memindahkan pemiliknya.
func (r *repository) RestoreShiftWithEmployee(ctx context.Context, id, employeeID int64, note string) error {
	return r.db.WithContext(ctx).Unscoped().Model(&EmployeeShift{}).Where("id = ?", id).
		Updates(map[string]any{"employee_id": employeeID, "deleted_at": nil, "notes": note}).Error
}

func (r *repository) GetEmployee(ctx context.Context, id int64) (*Employee, error) {
	var e Employee
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").First(&e, id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *repository) OnApprovedLeave(ctx context.Context, employeeID int64, date time.Time) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("leave_requests").
		Where("employee_id = ? AND status = 'DISETUJUI' AND ? BETWEEN start_date AND end_date", employeeID, day(date)).Count(&n).Error
	return n > 0, err
}

func (r *repository) UnitExists(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("units").Where("id = ? AND deleted_at IS NULL", id).Count(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------- Presensi

func (r *repository) ListAttendances(ctx context.Context, q AttendanceQuery) ([]Attendance, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Attendance{}).
		Joins("JOIN employees e ON e.id = attendances.employee_id AND e.deleted_at IS NULL").
		Where("attendances.attendance_date BETWEEN ? AND ?", day(q.DateFrom), day(q.DateTo))
	if q.EmployeeID > 0 {
		tx = tx.Where("attendances.employee_id = ?", q.EmployeeID)
	}
	if q.UnitID > 0 {
		tx = tx.Where("e.unit_id = ?", q.UnitID)
	}
	if q.Status != "" {
		tx = tx.Where("attendances.status = ?", q.Status)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(e.full_name) LIKE ? OR lower(e.employee_no) LIKE ?", like, like)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Attendance
	err := tx.Preload("Employee").Preload("Shift").Preload("Shift.Pattern", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Order("attendances.attendance_date DESC, attendances.check_in_at DESC NULLS LAST").
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetAttendance(ctx context.Context, id int64) (*Attendance, error) {
	var a Attendance
	err := r.db.WithContext(ctx).Preload("Employee").Preload("Shift").Preload("Shift.Pattern", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).First(&a, id).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) FindAttendance(ctx context.Context, employeeID int64, date time.Time, shiftID *int64) (*Attendance, error) {
	tx := r.db.WithContext(ctx).Where("employee_id = ? AND attendance_date = ?", employeeID, day(date))
	if shiftID != nil {
		tx = tx.Where("employee_shift_id = ?", *shiftID)
	} else {
		tx = tx.Where("employee_shift_id IS NULL")
	}
	var a Attendance
	if err := tx.First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) OpenAttendance(ctx context.Context, employeeID int64) (*Attendance, error) {
	var a Attendance
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("employee_id = ? AND check_in_at IS NOT NULL AND check_out_at IS NULL AND check_in_at >= now() - interval '36 hours'", employeeID).
		Order("check_in_at DESC").First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) HasAttendanceForShift(ctx context.Context, shiftID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Attendance{}).Where("employee_shift_id = ?", shiftID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CreateAttendance(ctx context.Context, a *Attendance) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(a).Error
}

func (r *repository) SaveAttendance(ctx context.Context, a *Attendance) error {
	return r.db.WithContext(ctx).Omit(clause.Associations, "created_at").Save(a).Error
}

// ---------------------------------------------------------------- Tukar shift

func (r *repository) ListSwaps(ctx context.Context, status string, employeeID int64, page, perPage int) ([]ShiftSwapRequest, int64, error) {
	tx := r.db.WithContext(ctx).Model(&ShiftSwapRequest{}).
		Joins("JOIN employee_shifts rs ON rs.id = shift_swap_requests.requester_shift_id").
		Joins("JOIN employee_shifts ts ON ts.id = shift_swap_requests.target_shift_id")
	if status != "" {
		tx = tx.Where("shift_swap_requests.status = ?", status)
	}
	if employeeID > 0 {
		tx = tx.Where("rs.employee_id = ? OR ts.employee_id = ?", employeeID, employeeID)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	var rows []ShiftSwapRequest
	err := tx.Preload("RequesterShift", unscoped).Preload("RequesterShift.Employee").Preload("RequesterShift.Pattern", unscoped).Preload("RequesterShift.Unit").
		Preload("TargetShift", unscoped).Preload("TargetShift.Employee").Preload("TargetShift.Pattern", unscoped).Preload("TargetShift.Unit").
		Order("shift_swap_requests.created_at DESC").Limit(perPage).Offset((page - 1) * perPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetSwap(ctx context.Context, id int64, lock bool) (*ShiftSwapRequest, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var s ShiftSwapRequest
	if err := tx.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) GetSwapDetail(ctx context.Context, id int64) (*ShiftSwapRequest, error) {
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	var s ShiftSwapRequest
	err := r.db.WithContext(ctx).
		Preload("RequesterShift", unscoped).Preload("RequesterShift.Employee").Preload("RequesterShift.Pattern", unscoped).Preload("RequesterShift.Unit").
		Preload("TargetShift", unscoped).Preload("TargetShift.Employee").Preload("TargetShift.Pattern", unscoped).Preload("TargetShift.Unit").
		First(&s, id).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) PendingSwapForShift(ctx context.Context, shiftID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&ShiftSwapRequest{}).
		Where("status = 'DIAJUKAN' AND (requester_shift_id = ? OR target_shift_id = ?)", shiftID, shiftID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CreateSwap(ctx context.Context, s *ShiftSwapRequest) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(s).Error
}

func (r *repository) UpdateSwap(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&ShiftSwapRequest{}).Where("id = ?", id).Updates(fields).Error
}

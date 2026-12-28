// Package hris_shift mengelola pola shift 24 jam, roster/jadwal pegawai, presensi, dan tukar shift.
package hris_shift

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// ShiftPattern memetakan tabel shift_patterns.
type ShiftPattern struct {
	ID          int64           `gorm:"primaryKey"`
	Code        string          `gorm:"column:code"`
	Name        string          `gorm:"column:name"`
	ShiftType   string          `gorm:"column:shift_type"`
	StartTime   response.Clock  `gorm:"column:start_time;type:time"`
	EndTime     response.Clock  `gorm:"column:end_time;type:time"`
	IsOvernight bool            `gorm:"column:is_overnight"`
	WorkHours   decimal.Decimal `gorm:"column:work_hours"`
	IsActive    bool            `gorm:"column:is_active"`
	CreatedAt   time.Time       `gorm:"column:created_at"`
	UpdatedAt   time.Time       `gorm:"column:updated_at"`
	DeletedAt   gorm.DeletedAt  `gorm:"column:deleted_at;index"`
}

// TableName memetakan ke tabel shift_patterns.
func (ShiftPattern) TableName() string { return "shift_patterns" }

// Window menghitung jam mulai & selesai shift pada tanggal tertentu (overnight melewati tengah malam).
func (p *ShiftPattern) Window(date time.Time) (time.Time, time.Time) {
	start := atClock(date, string(p.StartTime))
	end := atClock(date, string(p.EndTime))
	if p.IsOvernight || !end.After(start) {
		end = end.Add(24 * time.Hour)
	}
	return start, end
}

// IsOff memberi tahu apakah pola adalah libur.
func (p *ShiftPattern) IsOff() bool { return p.ShiftType == "OFF" }

func atClock(date time.Time, clock string) time.Time {
	t, err := time.Parse("15:04:05", clock)
	if err != nil {
		t, _ = time.Parse("15:04", clock)
	}
	return time.Date(date.Year(), date.Month(), date.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local)
}

// EmployeeShift memetakan tabel employee_shifts (roster).
type EmployeeShift struct {
	ID             int64          `gorm:"primaryKey"`
	EmployeeID     int64          `gorm:"column:employee_id"`
	ShiftDate      time.Time      `gorm:"column:shift_date;type:date"`
	ShiftPatternID int64          `gorm:"column:shift_pattern_id"`
	UnitID         *int64         `gorm:"column:unit_id"`
	Status         string         `gorm:"column:status"`
	Notes          *string        `gorm:"column:notes"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at;index"`

	Employee *Employee     `gorm:"foreignKey:EmployeeID"`
	Pattern  *ShiftPattern `gorm:"foreignKey:ShiftPatternID"`
	Unit     *Unit         `gorm:"foreignKey:UnitID"`
}

// TableName memetakan ke tabel employee_shifts.
func (EmployeeShift) TableName() string { return "employee_shifts" }

// Attendance memetakan tabel attendances.
type Attendance struct {
	ID                int64            `gorm:"primaryKey"`
	EmployeeID        int64            `gorm:"column:employee_id"`
	EmployeeShiftID   *int64           `gorm:"column:employee_shift_id"`
	AttendanceDate    time.Time        `gorm:"column:attendance_date;type:date"`
	CheckInAt         *time.Time       `gorm:"column:check_in_at"`
	CheckOutAt        *time.Time       `gorm:"column:check_out_at"`
	CheckInMethod     *string          `gorm:"column:check_in_method"`
	CheckOutMethod    *string          `gorm:"column:check_out_method"`
	CheckInLat        *decimal.Decimal `gorm:"column:check_in_lat"`
	CheckInLng        *decimal.Decimal `gorm:"column:check_in_lng"`
	CheckOutLat       *decimal.Decimal `gorm:"column:check_out_lat"`
	CheckOutLng       *decimal.Decimal `gorm:"column:check_out_lng"`
	LateMinutes       int              `gorm:"column:late_minutes"`
	EarlyLeaveMinutes int              `gorm:"column:early_leave_minutes"`
	Status            string           `gorm:"column:status"`
	DeviceID          *string          `gorm:"column:device_id"`
	Notes             *string          `gorm:"column:notes"`
	CreatedAt         time.Time        `gorm:"column:created_at"`
	UpdatedAt         time.Time        `gorm:"column:updated_at"`

	Employee *Employee      `gorm:"foreignKey:EmployeeID"`
	Shift    *EmployeeShift `gorm:"foreignKey:EmployeeShiftID"`
}

// TableName memetakan ke tabel attendances.
func (Attendance) TableName() string { return "attendances" }

// ShiftSwapRequest memetakan tabel shift_swap_requests.
type ShiftSwapRequest struct {
	ID               int64      `gorm:"primaryKey"`
	RequesterShiftID int64      `gorm:"column:requester_shift_id"`
	TargetShiftID    int64      `gorm:"column:target_shift_id"`
	Reason           *string    `gorm:"column:reason"`
	Status           string     `gorm:"column:status"`
	ApprovedBy       *int64     `gorm:"column:approved_by"`
	ApprovedAt       *time.Time `gorm:"column:approved_at"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at"`

	RequesterShift *EmployeeShift `gorm:"foreignKey:RequesterShiftID"`
	TargetShift    *EmployeeShift `gorm:"foreignKey:TargetShiftID"`
}

// TableName memetakan ke tabel shift_swap_requests.
func (ShiftSwapRequest) TableName() string { return "shift_swap_requests" }

// Employee (ringkas) untuk relasi.
type Employee struct {
	ID         int64          `gorm:"primaryKey"`
	EmployeeNo string         `gorm:"column:employee_no"`
	FullName   string         `gorm:"column:full_name"`
	Profession string         `gorm:"column:profession"`
	UnitID     *int64         `gorm:"column:unit_id"`
	Status     string         `gorm:"column:status"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName memetakan ke tabel employees.
func (Employee) TableName() string { return "employees" }

// Unit (ringkas).
type Unit struct {
	ID   int64  `gorm:"primaryKey"`
	Code string `gorm:"column:code"`
	Name string `gorm:"column:name"`
}

// TableName memetakan ke tabel units.
func (Unit) TableName() string { return "units" }

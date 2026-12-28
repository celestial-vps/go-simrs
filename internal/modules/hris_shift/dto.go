package hris_shift

import "time"

// Toleransi keterlambatan (menit) sebelum presensi dianggap TERLAMBAT.
const LateGraceMinutes = 5

// Batas operasi massal roster.
const (
	MaxBulkDays      = 62
	MaxBulkEmployees = 200
)

// ---------- Pola shift ----------

// ShiftPatternRequest dipakai untuk create/update pola shift.
type ShiftPatternRequest struct {
	Code      string `json:"code" binding:"required,min=2,max=20"`
	Name      string `json:"name" binding:"required,min=2,max=60"`
	ShiftType string `json:"shift_type" binding:"required,oneof=PAGI SIANG MALAM LONG_SHIFT ON_CALL OFF NON_SHIFT"`
	StartTime string `json:"start_time" binding:"required"`
	EndTime   string `json:"end_time" binding:"required"`
	IsActive  *bool  `json:"is_active"`
}

// ShiftPatternResponse adalah pola shift.
type ShiftPatternResponse struct {
	ID          int64  `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	ShiftType   string `json:"shift_type"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	IsOvernight bool   `json:"is_overnight"`
	WorkHours   string `json:"work_hours"`
	IsActive    bool   `json:"is_active"`
}

// ---------- Roster ----------

// RosterQuery adalah filter jadwal shift.
type RosterQuery struct {
	DateFrom   time.Time
	DateTo     time.Time
	EmployeeID int64
	UnitID     int64
	PatternID  int64
	Status     string
	Search     string
	Page       int
	PerPage    int
}

// ShiftRequest adalah payload POST /hris/shifts.
type ShiftRequest struct {
	EmployeeID     int64   `json:"employee_id" binding:"required,gt=0"`
	ShiftDate      string  `json:"shift_date" binding:"required"`
	ShiftPatternID int64   `json:"shift_pattern_id" binding:"required,gt=0"`
	UnitID         *int64  `json:"unit_id"`
	Notes          *string `json:"notes" binding:"omitempty,max=255"`
}

// UpdateShiftRequest adalah payload PUT /hris/shifts/:id.
type UpdateShiftRequest struct {
	ShiftPatternID *int64  `json:"shift_pattern_id" binding:"omitempty,gt=0"`
	UnitID         *int64  `json:"unit_id"`
	Status         *string `json:"status" binding:"omitempty,oneof=TERJADWAL ABSEN CUTI DIBATALKAN"`
	Notes          *string `json:"notes" binding:"omitempty,max=255"`
}

// BulkShiftRequest membuat roster untuk banyak pegawai pada rentang tanggal.
type BulkShiftRequest struct {
	EmployeeIDs    []int64 `json:"employee_ids" binding:"required,min=1"`
	DateFrom       string  `json:"date_from" binding:"required"`
	DateTo         string  `json:"date_to" binding:"required"`
	ShiftPatternID int64   `json:"shift_pattern_id" binding:"required,gt=0"`
	UnitID         *int64  `json:"unit_id"`
	// Hari dalam minggu yang dijadwalkan (1=Senin..7=Minggu). Kosong = setiap hari.
	Weekdays []int   `json:"weekdays" binding:"dive,min=1,max=7"`
	Notes    *string `json:"notes" binding:"omitempty,max=255"`
}

// BulkSkip menjelaskan baris yang tidak dibuat.
type BulkSkip struct {
	EmployeeID int64  `json:"employee_id"`
	ShiftDate  string `json:"shift_date"`
	Reason     string `json:"reason"`
}

// BulkShiftResult hasil pembuatan roster massal.
type BulkShiftResult struct {
	Created int        `json:"created"`
	Skipped []BulkSkip `json:"skipped"`
}

// RefItem ringkasan referensi.
type RefItem struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// EmployeeBrief ringkasan pegawai.
type EmployeeBrief struct {
	ID         int64  `json:"id"`
	EmployeeNo string `json:"employee_no"`
	FullName   string `json:"full_name"`
	Profession string `json:"profession"`
}

// ShiftResponse adalah satu baris roster.
type ShiftResponse struct {
	ID        int64                 `json:"id"`
	Employee  *EmployeeBrief        `json:"employee"`
	ShiftDate string                `json:"shift_date"`
	Pattern   *ShiftPatternResponse `json:"pattern"`
	Unit      *RefItem              `json:"unit"`
	Status    string                `json:"status"`
	Notes     *string               `json:"notes"`
	StartsAt  *time.Time            `json:"starts_at"`
	EndsAt    *time.Time            `json:"ends_at"`
}

// ---------- Presensi ----------

// AttendanceQuery adalah filter presensi.
type AttendanceQuery struct {
	DateFrom   time.Time
	DateTo     time.Time
	EmployeeID int64
	UnitID     int64
	Status     string
	Search     string
	Page       int
	PerPage    int
}

// CheckRequest adalah payload check-in / check-out.
type CheckRequest struct {
	EmployeeID      int64    `json:"employee_id" binding:"required,gt=0"`
	EmployeeShiftID *int64   `json:"employee_shift_id"`
	Method          string   `json:"method" binding:"required,oneof=BIOMETRIK GPS RFID MANUAL"`
	Latitude        *float64 `json:"latitude" binding:"omitempty,min=-90,max=90"`
	Longitude       *float64 `json:"longitude" binding:"omitempty,min=-180,max=180"`
	DeviceID        *string  `json:"device_id" binding:"omitempty,max=60"`
	Notes           *string  `json:"notes" binding:"omitempty,max=255"`
}

// ManualAttendanceRequest mencatat presensi manual (izin, sakit, dinas luar, koreksi).
type ManualAttendanceRequest struct {
	EmployeeID      int64   `json:"employee_id" binding:"required,gt=0"`
	EmployeeShiftID *int64  `json:"employee_shift_id"`
	AttendanceDate  string  `json:"attendance_date" binding:"required"`
	CheckInAt       *string `json:"check_in_at"`  // RFC3339 atau "YYYY-MM-DDTHH:MM"
	CheckOutAt      *string `json:"check_out_at"` // RFC3339 atau "YYYY-MM-DDTHH:MM"
	Status          string  `json:"status" binding:"required,oneof=HADIR TERLAMBAT ALPA IZIN SAKIT CUTI DINAS_LUAR"`
	Notes           string  `json:"notes" binding:"required,min=3,max=255"`
}

// AttendanceResponse adalah satu presensi.
type AttendanceResponse struct {
	ID                int64          `json:"id"`
	Employee          *EmployeeBrief `json:"employee"`
	EmployeeShiftID   *int64         `json:"employee_shift_id"`
	ShiftName         *string        `json:"shift_name"`
	AttendanceDate    string         `json:"attendance_date"`
	CheckInAt         *time.Time     `json:"check_in_at"`
	CheckOutAt        *time.Time     `json:"check_out_at"`
	CheckInMethod     *string        `json:"check_in_method"`
	CheckOutMethod    *string        `json:"check_out_method"`
	LateMinutes       int            `json:"late_minutes"`
	EarlyLeaveMinutes int            `json:"early_leave_minutes"`
	Status            string         `json:"status"`
	DeviceID          *string        `json:"device_id"`
	Notes             *string        `json:"notes"`
}

// ---------- Tukar shift ----------

// SwapRequest adalah payload POST /hris/shift-swaps.
type SwapRequest struct {
	RequesterShiftID int64   `json:"requester_shift_id" binding:"required,gt=0"`
	TargetShiftID    int64   `json:"target_shift_id" binding:"required,gt=0"`
	Reason           *string `json:"reason" binding:"omitempty,max=255"`
}

// SwapResponse adalah satu permohonan tukar shift.
type SwapResponse struct {
	ID             int64          `json:"id"`
	RequesterShift *ShiftResponse `json:"requester_shift"`
	TargetShift    *ShiftResponse `json:"target_shift"`
	Reason         *string        `json:"reason"`
	Status         string         `json:"status"`
	ApprovedBy     *int64         `json:"approved_by"`
	ApprovedAt     *time.Time     `json:"approved_at"`
	CreatedAt      time.Time      `json:"created_at"`
}

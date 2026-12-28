// Package doctor_schedule mengelola jadwal praktik dokter multi-sesi, pengecualian jadwal (cuti/libur/pengganti),
// serta ketersediaan & kuota per kategori penjamin (JKN / asuransi / umum) yang dipakai booking dan registrasi.
package doctor_schedule

import (
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Employee adalah ringkasan pegawai (tabel employees).
type Employee struct {
	ID             int64   `gorm:"primaryKey"`
	EmployeeNo     string  `gorm:"column:employee_no"`
	FullName       string  `gorm:"column:full_name"`
	FrontTitle     *string `gorm:"column:front_title"`
	BackTitle      *string `gorm:"column:back_title"`
	Specialization *string `gorm:"column:specialization"`
	Status         string  `gorm:"column:status"`
}

// TableName memetakan ke tabel employees.
func (Employee) TableName() string { return "employees" }

// Doctor memetakan tabel doctors.
type Doctor struct {
	ID               int64          `gorm:"primaryKey"`
	EmployeeID       int64          `gorm:"column:employee_id"`
	BPJSDoctorCode   *string        `gorm:"column:bpjs_doctor_code"`
	MainPolyclinicID *int64         `gorm:"column:main_polyclinic_id"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deleted_at"`

	Employee *Employee `gorm:"foreignKey:EmployeeID"`
}

// TableName memetakan ke tabel doctors.
func (Doctor) TableName() string { return "doctors" }

// Polyclinic memetakan tabel polyclinics (lookup).
type Polyclinic struct {
	ID                int64          `gorm:"primaryKey"`
	Code              string         `gorm:"column:code"`
	Name              string         `gorm:"column:name"`
	Category          string         `gorm:"column:category"`
	QueueCluster      string         `gorm:"column:queue_cluster"`
	AvgServiceMinutes int            `gorm:"column:avg_service_minutes"`
	IsExecutive       bool           `gorm:"column:is_executive"`
	IsActive          bool           `gorm:"column:is_active"`
	DeletedAt         gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName memetakan ke tabel polyclinics.
func (Polyclinic) TableName() string { return "polyclinics" }

// Schedule memetakan tabel doctor_schedules.
type Schedule struct {
	ID             int64          `gorm:"primaryKey"`
	DoctorID       int64          `gorm:"column:doctor_id"`
	PolyclinicID   int64          `gorm:"column:polyclinic_id"`
	DayOfWeek      int16          `gorm:"column:day_of_week"`
	SessionNo      int16          `gorm:"column:session_no"`
	StartTime      response.Clock `gorm:"column:start_time;type:time"`
	EndTime        response.Clock `gorm:"column:end_time;type:time"`
	QuotaJKN       int            `gorm:"column:quota_jkn"`
	QuotaGeneral   int            `gorm:"column:quota_general"`
	QuotaInsurance int            `gorm:"column:quota_insurance"`
	QuotaOnlinePct int16          `gorm:"column:quota_online_pct"`
	RoomName       *string        `gorm:"column:room_name"`
	ValidFrom      time.Time      `gorm:"column:valid_from;type:date"`
	ValidTo        *time.Time     `gorm:"column:valid_to;type:date"`
	IsActive       bool           `gorm:"column:is_active"`
	BlockedReason  *string        `gorm:"column:blocked_reason"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at;index"`

	Doctor     *Doctor     `gorm:"foreignKey:DoctorID"`
	Polyclinic *Polyclinic `gorm:"foreignKey:PolyclinicID"`
}

// TableName memetakan ke tabel doctor_schedules.
func (Schedule) TableName() string { return "doctor_schedules" }

// ScheduleException memetakan tabel doctor_schedule_exceptions.
type ScheduleException struct {
	ID                  int64     `gorm:"primaryKey"`
	DoctorID            int64     `gorm:"column:doctor_id"`
	ScheduleID          *int64    `gorm:"column:schedule_id"`
	ExceptionDate       time.Time `gorm:"column:exception_date;type:date"`
	ExceptionType       string    `gorm:"column:exception_type"`
	ReplacementDoctorID *int64    `gorm:"column:replacement_doctor_id"`
	Reason              *string   `gorm:"column:reason"`
	CreatedAt           time.Time `gorm:"column:created_at"`
	UpdatedAt           time.Time `gorm:"column:updated_at"`

	Doctor      *Doctor   `gorm:"foreignKey:DoctorID"`
	Replacement *Doctor   `gorm:"foreignKey:ReplacementDoctorID"`
	Schedule    *Schedule `gorm:"foreignKey:ScheduleID"`
}

// TableName memetakan ke tabel doctor_schedule_exceptions.
func (ScheduleException) TableName() string { return "doctor_schedule_exceptions" }

// sessionRow adalah hasil query sesi praktik pada satu tanggal.
type sessionRow struct {
	ID                int64
	DoctorID          int64
	EmployeeID        int64
	DoctorName        string
	PolyclinicID      int64
	PolyclinicName    string
	QueueCluster      string
	AvgServiceMinutes int
	SessionNo         int16
	StartTime         response.Clock
	EndTime           response.Clock
	QuotaJKN          int
	QuotaGeneral      int
	QuotaInsurance    int
	QuotaOnlinePct    int16
	RoomName          *string
	CanPractice       bool
}

// usageRow adalah pemakaian kuota per jadwal & kategori.
type usageRow struct {
	ScheduleID int64
	Category   string
	Total      int
	Online     int
}

// Package customer_care mengelola pengaduan pasien dengan SLA, survei Indeks Kepuasan Masyarakat (IKM, Permenpan RB
// No. 14/2017: 9 unsur bernilai 1-4), dan jadwal pengingat kontrol (pengiriman WhatsApp/email aktif di Fase 6).
package customer_care

import (
	"time"

	"gorm.io/gorm"
)

// Complaint memetakan tabel complaint_tickets.
type Complaint struct {
	ID              int64          `gorm:"primaryKey"`
	TicketNo        string         `gorm:"column:ticket_no"`
	PatientID       *int64         `gorm:"column:patient_id"`
	ReporterName    *string        `gorm:"column:reporter_name"`
	ReporterContact *string        `gorm:"column:reporter_contact"`
	Channel         string         `gorm:"column:channel"`
	Category        string         `gorm:"column:category"`
	UnitID          *int64         `gorm:"column:unit_id"`
	Description     string         `gorm:"column:description"`
	Severity        string         `gorm:"column:severity"`
	Status          string         `gorm:"column:status"`
	AssignedTo      *int64         `gorm:"column:assigned_to"`
	DueAt           *time.Time     `gorm:"column:due_at"`
	Resolution      *string        `gorm:"column:resolution"`
	ResolvedAt      *time.Time     `gorm:"column:resolved_at"`
	FirstResponseAt *time.Time     `gorm:"column:first_response_at"`
	CreatedAt       time.Time      `gorm:"column:created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName memetakan ke tabel complaint_tickets.
func (Complaint) TableName() string { return "complaint_tickets" }

// Survey memetakan tabel ikm_surveys.
type Survey struct {
	ID             int64     `gorm:"primaryKey"`
	PatientID      *int64    `gorm:"column:patient_id"`
	RegistrationID *int64    `gorm:"column:registration_id"`
	UnitID         *int64    `gorm:"column:unit_id"`
	SurveyDate     time.Time `gorm:"column:survey_date;type:date"`
	Answers        string    `gorm:"column:answers;type:jsonb"`
	IKMScore       *float64  `gorm:"column:ikm_score"`
	Comment        *string   `gorm:"column:comment"`
	Channel        string    `gorm:"column:channel"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel ikm_surveys.
func (Survey) TableName() string { return "ikm_surveys" }

// Reminder memetakan tabel control_reminders.
type Reminder struct {
	ID             int64      `gorm:"primaryKey"`
	PatientID      int64      `gorm:"column:patient_id"`
	RegistrationID *int64     `gorm:"column:registration_id"`
	PolyclinicID   *int64     `gorm:"column:polyclinic_id"`
	DoctorID       *int64     `gorm:"column:doctor_id"`
	ControlDate    time.Time  `gorm:"column:control_date;type:date"`
	RemindAt       time.Time  `gorm:"column:remind_at"`
	Channel        string     `gorm:"column:channel"`
	Status         string     `gorm:"column:status"`
	SentAt         *time.Time `gorm:"column:sent_at"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel control_reminders.
func (Reminder) TableName() string { return "control_reminders" }

// complaintRow adalah pengaduan beserta nama referensi.
type complaintRow struct {
	Complaint
	PatientName     *string
	MedicalRecordNo *string
	UnitName        *string
	AssigneeName    *string
}

// surveyRow adalah survei beserta nama referensi.
type surveyRow struct {
	Survey
	PatientName *string
	UnitName    *string
}

// reminderRow adalah pengingat beserta nama referensi.
type reminderRow struct {
	Reminder
	PatientName     string
	MedicalRecordNo string
	Phone           *string
	PolyclinicName  *string
	DoctorName      *string
}

// Package emergency mengelola IGD: triase (Merah/Kuning/Hijau/Hitam) dengan response time, papan zona IGD,
// dan aktivasi kode darurat (Code Blue, Stroke, STEMI, Sepsis, Trauma, dll.).
package emergency

import (
	"time"

	"gorm.io/gorm"
)

// Triage memetakan triage_records.
type Triage struct {
	ID                int64          `gorm:"primaryKey"`
	RegistrationID    int64          `gorm:"column:registration_id"`
	PatientID         int64          `gorm:"column:patient_id"`
	Method            string         `gorm:"column:method"`
	Level             int16          `gorm:"column:level"`
	Color             string         `gorm:"column:color"`
	ChiefComplaint    string         `gorm:"column:chief_complaint"`
	MechanismOfInjury *string        `gorm:"column:mechanism_of_injury"`
	ArrivalMode       *string        `gorm:"column:arrival_mode"`
	VitalSignID       *int64         `gorm:"column:vital_sign_id"`
	NeedsResources    *int16         `gorm:"column:needs_resources"`
	TriagedBy         *int64         `gorm:"column:triaged_by"`
	TriagedAt         time.Time      `gorm:"column:triaged_at"`
	SeenByDoctorAt    *time.Time     `gorm:"column:seen_by_doctor_at"`
	ResponseMinutes   *int           `gorm:"column:response_minutes"`
	CreatedAt         time.Time      `gorm:"column:created_at"`
	UpdatedAt         time.Time      `gorm:"column:updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Triage) TableName() string { return "triage_records" }

// Activation memetakan emergency_activations.
type Activation struct {
	ID                  int64      `gorm:"primaryKey"`
	RegistrationID      *int64     `gorm:"column:registration_id"`
	PatientID           *int64     `gorm:"column:patient_id"`
	CodeType            string     `gorm:"column:code_type"`
	Location            string     `gorm:"column:location"`
	ActivatedBy         *int64     `gorm:"column:activated_by"`
	ActivatedAt         time.Time  `gorm:"column:activated_at"`
	TeamArrivedAt       *time.Time `gorm:"column:team_arrived_at"`
	DoorToNeedleMinutes *int       `gorm:"column:door_to_needle_minutes"`
	EndedAt             *time.Time `gorm:"column:ended_at"`
	Outcome             *string    `gorm:"column:outcome"`
	TeamMembers         *string    `gorm:"column:team_members;type:jsonb"`
	Notes               *string    `gorm:"column:notes"`
	CreatedAt           time.Time  `gorm:"column:created_at"`
	UpdatedAt           time.Time  `gorm:"column:updated_at"`
}

func (Activation) TableName() string { return "emergency_activations" }

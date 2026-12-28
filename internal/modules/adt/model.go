// Package adt mengelola Admission-Discharge-Transfer rawat inap: peta bed real-time, reservasi bed, admisi,
// mutasi/pindah bed (naik/turun kelas, ICU), rencana pulang (discharge planning), pemulangan, dan status bed.
package adt

import (
	"time"

	"gorm.io/gorm"
)

// Ward memetakan tabel wards.
type Ward struct {
	ID             int64          `gorm:"primaryKey"`
	Code           string         `gorm:"column:code"`
	Name           string         `gorm:"column:name"`
	WardClass      string         `gorm:"column:ward_class"`
	GenderPolicy   string         `gorm:"column:gender_policy"`
	IsCriticalCare bool           `gorm:"column:is_critical_care"`
	IsActive       bool           `gorm:"column:is_active"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName memetakan ke tabel wards.
func (Ward) TableName() string { return "wards" }

// Bed memetakan tabel beds.
type Bed struct {
	ID        int64          `gorm:"primaryKey"`
	RoomID    int64          `gorm:"column:room_id"`
	WardID    int64          `gorm:"column:ward_id"`
	BedCode   string         `gorm:"column:bed_code"`
	Status    string         `gorm:"column:status"`
	IsActive  bool           `gorm:"column:is_active"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`

	Ward *Ward `gorm:"foreignKey:WardID"`
}

// TableName memetakan ke tabel beds.
func (Bed) TableName() string { return "beds" }

// Admission memetakan tabel admissions.
type Admission struct {
	ID                 int64          `gorm:"primaryKey"`
	RegistrationID     int64          `gorm:"column:registration_id"`
	PatientID          int64          `gorm:"column:patient_id"`
	AdmissionNo        string         `gorm:"column:admission_no"`
	AdmittedAt         time.Time      `gorm:"column:admitted_at"`
	AdmissionSource    string         `gorm:"column:admission_source"`
	DPJPID             *int64         `gorm:"column:dpjp_id"`
	WardClassRight     *string        `gorm:"column:ward_class_right"`
	WardClassActual    *string        `gorm:"column:ward_class_actual"`
	DiagnosisOnAdmit   *string        `gorm:"column:diagnosis_on_admit"`
	PlannedLOSDays     *int           `gorm:"column:planned_los_days"`
	SPRINo             *string        `gorm:"column:spri_no"`
	DischargedAt       *time.Time     `gorm:"column:discharged_at"`
	DischargeType      *string        `gorm:"column:discharge_type"`
	DischargeCondition *string        `gorm:"column:discharge_condition"`
	DeathAt            *time.Time     `gorm:"column:death_at"`
	Status             string         `gorm:"column:status"`
	CreatedBy          *int64         `gorm:"column:created_by"`
	CreatedAt          time.Time      `gorm:"column:created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName memetakan ke tabel admissions.
func (Admission) TableName() string { return "admissions" }

// Reservation memetakan tabel bed_reservations.
type Reservation struct {
	ID             int64     `gorm:"primaryKey"`
	PatientID      int64     `gorm:"column:patient_id"`
	BedID          int64     `gorm:"column:bed_id"`
	RegistrationID *int64    `gorm:"column:registration_id"`
	ReservedFrom   time.Time `gorm:"column:reserved_from"`
	ReservedUntil  time.Time `gorm:"column:reserved_until"`
	Status         string    `gorm:"column:status"`
	Notes          *string   `gorm:"column:notes"`
	CreatedBy      *int64    `gorm:"column:created_by"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel bed_reservations.
func (Reservation) TableName() string { return "bed_reservations" }

// Assignment memetakan tabel bed_assignments.
type Assignment struct {
	ID            int64      `gorm:"primaryKey"`
	AdmissionID   int64      `gorm:"column:admission_id"`
	BedID         int64      `gorm:"column:bed_id"`
	StartAt       time.Time  `gorm:"column:start_at"`
	EndAt         *time.Time `gorm:"column:end_at"`
	Reason        string     `gorm:"column:reason"`
	MutationNotes *string    `gorm:"column:mutation_notes"`
	AssignedBy    *int64     `gorm:"column:assigned_by"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel bed_assignments.
func (Assignment) TableName() string { return "bed_assignments" }

// DischargePlan memetakan tabel discharge_plans.
type DischargePlan struct {
	ID             int64      `gorm:"primaryKey"`
	AdmissionID    int64      `gorm:"column:admission_id"`
	PlannedDate    *time.Time `gorm:"column:planned_date;type:date"`
	NeedsHomeCare  bool       `gorm:"column:needs_home_care"`
	NeedsEquipment bool       `gorm:"column:needs_equipment"`
	EducationGiven bool       `gorm:"column:education_given"`
	TransportPlan  *string    `gorm:"column:transport_plan"`
	MedicationPlan *string    `gorm:"column:medication_plan"`
	FollowUpPlan   *string    `gorm:"column:follow_up_plan"`
	SocialIssues   *string    `gorm:"column:social_issues"`
	Checklist      *string    `gorm:"column:checklist;type:jsonb"`
	PreparedBy     *int64     `gorm:"column:prepared_by"`
	Status         string     `gorm:"column:status"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel discharge_plans.
func (DischargePlan) TableName() string { return "discharge_plans" }

// bedMapRow adalah baris v_bed_map ditambah atribut bangsal & reservasi aktif.
type bedMapRow struct {
	BedID           int64
	BedCode         string
	BedStatus       string
	RoomID          int64
	RoomName        string
	WardID          int64
	WardName        string
	WardClass       string
	GenderPolicy    string
	IsCriticalCare  bool
	AdmissionID     *int64
	PatientID       *int64
	MedicalRecordNo *string
	PatientName     *string
	PatientGender   *string
	OccupiedSince   *time.Time
	ReservationID   *int64
	ReservedFor     *string
	ReservedUntil   *time.Time
}

// patientRef adalah data pasien untuk validasi.
type patientRef struct {
	ID              int64
	MedicalRecordNo string
	FullName        string
	Gender          string
	Status          string
	IsDeceased      bool
}

// admissionRow adalah admisi beserta pasien, bed aktif, dan DPJP.
type admissionRow struct {
	Admission
	RegistrationNo  string
	PayerName       string
	MedicalRecordNo string
	PatientName     string
	PatientGender   string
	PatientBirth    time.Time
	DPJPName        *string
	BedID           *int64
	BedCode         *string
	RoomName        *string
	WardID          *int64
	WardName        *string
	WardClass       *string
}

// assignmentRow adalah riwayat bed.
type assignmentRow struct {
	Assignment
	BedCode   string
	RoomName  string
	WardName  string
	WardClass string
}

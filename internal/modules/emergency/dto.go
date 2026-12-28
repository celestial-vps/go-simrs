package emergency

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// TriageRequest input triase. Level 1-2 = Merah, 3 = Kuning, 4-5 = Hijau; Hitam = meninggal saat datang (DOA).
type TriageRequest struct {
	Method            string           `json:"method" binding:"omitempty,oneof=ESI ATS CTAS MTS"`
	Level             int16            `json:"level" binding:"required,min=1,max=5"`
	DeathOnArrival    bool             `json:"death_on_arrival"`
	ChiefComplaint    string           `json:"chief_complaint" binding:"required,min=3"`
	MechanismOfInjury *string          `json:"mechanism_of_injury" binding:"omitempty,max=100"`
	ArrivalMode       *string          `json:"arrival_mode" binding:"omitempty,max=20"`
	NeedsResources    *int16           `json:"needs_resources" binding:"omitempty,min=0,max=10"`
	Systolic          *int16           `json:"systolic"`
	Diastolic         *int16           `json:"diastolic"`
	HeartRate         *int16           `json:"heart_rate"`
	RespiratoryRate   *int16           `json:"respiratory_rate"`
	SpO2              *int16           `json:"spo2" binding:"omitempty,min=0,max=100"`
	TemperatureC      *decimal.Decimal `json:"temperature_c"`
	GCSEye            *int16           `json:"gcs_eye" binding:"omitempty,min=1,max=4"`
	GCSVerbal         *int16           `json:"gcs_verbal" binding:"omitempty,min=1,max=5"`
	GCSMotor          *int16           `json:"gcs_motor" binding:"omitempty,min=1,max=6"`
	PainScore         *int16           `json:"pain_score" binding:"omitempty,min=0,max=10"`
}

// BoardItem adalah pasien IGD di papan zona.
type BoardItem struct {
	RegistrationID  int64      `json:"registration_id"`
	RegistrationNo  string     `json:"registration_no"`
	RegistrationAt  time.Time  `json:"registration_at"`
	Status          string     `json:"status"`
	PatientID       int64      `json:"patient_id"`
	MedicalRecordNo string     `json:"medical_record_no"`
	PatientName     string     `json:"patient_name"`
	Gender          string     `json:"gender"`
	BirthDate       time.Time  `json:"birth_date"`
	PayerName       string     `json:"payer_name"`
	DoctorName      *string    `json:"doctor_name"`
	TriageID        *int64     `json:"triage_id"`
	Level           *int16     `json:"level"`
	Color           *string    `json:"color"`
	ChiefComplaint  *string    `json:"chief_complaint"`
	TriagedAt       *time.Time `json:"triaged_at"`
	SeenByDoctorAt  *time.Time `json:"seen_by_doctor_at"`
	ResponseMinutes *int       `json:"response_minutes"`
	WaitingMinutes  int        `json:"waiting_minutes"`
	TargetMinutes   int        `json:"target_minutes"`
	IsOverdue       bool       `json:"is_overdue"`
	ActiveCode      *string    `json:"active_code"`
}

// BoardSummary ringkasan papan IGD.
type BoardSummary struct {
	Items      []BoardItem    `json:"items"`
	ByColor    map[string]int `json:"by_color"`
	Untriaged  int            `json:"untriaged"`
	AvgRespMin float64        `json:"avg_response_minutes"`
}

// ActivationRequest aktivasi kode darurat.
type ActivationRequest struct {
	RegistrationID *int64  `json:"registration_id"`
	CodeType       string  `json:"code_type" binding:"required,oneof=CODE_BLUE CODE_STROKE CODE_STEMI CODE_RED CODE_PINK CODE_SEPSIS CODE_TRAUMA CODE_OBSTETRI"`
	Location       string  `json:"location" binding:"required,min=2,max=150"`
	Notes          *string `json:"notes"`
}

// ActivationUpdate perkembangan aktivasi.
type ActivationUpdate struct {
	Action              string          `json:"action" binding:"required,oneof=TEAM_ARRIVED END"`
	DoorToNeedleMinutes *int            `json:"door_to_needle_minutes" binding:"omitempty,min=0,max=1440"`
	Outcome             *string         `json:"outcome" binding:"omitempty,max=100"`
	TeamMembers         json.RawMessage `json:"team_members"`
	Notes               *string         `json:"notes"`
}

// ActivationRow aktivasi kode.
type ActivationRow struct {
	ID                  int64           `json:"id"`
	RegistrationID      *int64          `json:"registration_id"`
	PatientName         *string         `json:"patient_name"`
	MedicalRecordNo     *string         `json:"medical_record_no"`
	CodeType            string          `json:"code_type"`
	Location            string          `json:"location"`
	ActivatedByName     *string         `json:"activated_by_name"`
	ActivatedAt         time.Time       `json:"activated_at"`
	TeamArrivedAt       *time.Time      `json:"team_arrived_at"`
	ResponseSeconds     *int            `json:"response_seconds"`
	DoorToNeedleMinutes *int            `json:"door_to_needle_minutes"`
	EndedAt             *time.Time      `json:"ended_at"`
	Outcome             *string         `json:"outcome"`
	TeamMembers         json.RawMessage `json:"team_members"`
	Notes               *string         `json:"notes"`
}

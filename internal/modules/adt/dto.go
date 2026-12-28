package adt

import "time"

// BedMapQuery adalah filter peta bed.
type BedMapQuery struct {
	WardID    int64
	WardClass string
	Status    string
}

// BedItem adalah satu bed di peta bed.
type BedItem struct {
	BedID           int64      `json:"bed_id"`
	BedCode         string     `json:"bed_code"`
	Status          string     `json:"status"`
	RoomID          int64      `json:"room_id"`
	RoomName        string     `json:"room_name"`
	AdmissionID     *int64     `json:"admission_id"`
	PatientID       *int64     `json:"patient_id"`
	MedicalRecordNo *string    `json:"medical_record_no"`
	PatientName     *string    `json:"patient_name"`
	PatientGender   *string    `json:"patient_gender"`
	OccupiedSince   *time.Time `json:"occupied_since"`
	ReservationID   *int64     `json:"reservation_id"`
	ReservedFor     *string    `json:"reserved_for"`
	ReservedUntil   *time.Time `json:"reserved_until"`
}

// WardMap adalah ringkasan satu bangsal beserta bed-nya.
type WardMap struct {
	WardID         int64          `json:"ward_id"`
	WardName       string         `json:"ward_name"`
	WardClass      string         `json:"ward_class"`
	GenderPolicy   string         `json:"gender_policy"`
	IsCriticalCare bool           `json:"is_critical_care"`
	Counts         map[string]int `json:"counts"`
	Total          int            `json:"total"`
	OccupancyPct   float64        `json:"occupancy_pct"`
	Beds           []BedItem      `json:"beds"`
}

// BedMapResponse adalah peta bed seluruh bangsal.
type BedMapResponse struct {
	Wards     []WardMap      `json:"wards"`
	Summary   map[string]int `json:"summary"`
	Total     int            `json:"total"`
	Generated time.Time      `json:"generated_at"`
}

// WardLookup adalah item lookup bangsal.
type WardLookup struct {
	ID             int64  `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	WardClass      string `json:"ward_class"`
	GenderPolicy   string `json:"gender_policy"`
	IsCriticalCare bool   `json:"is_critical_care"`
}

// BedStatusRequest mengubah status bed secara manual.
type BedStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=AVAILABLE CLEANING MAINTENANCE BLOCKED"`
}

// ReservationRequest memesan bed untuk pasien.
type ReservationRequest struct {
	PatientID      int64   `json:"patient_id" binding:"required,gt=0"`
	BedID          int64   `json:"bed_id" binding:"required,gt=0"`
	RegistrationID *int64  `json:"registration_id"`
	ReservedFrom   string  `json:"reserved_from" binding:"required"`
	ReservedUntil  string  `json:"reserved_until" binding:"required"`
	Notes          *string `json:"notes" binding:"omitempty,max=255"`
}

// ReservationResponse adalah reservasi bed.
type ReservationResponse struct {
	ID              int64     `json:"id"`
	PatientID       int64     `json:"patient_id"`
	PatientName     string    `json:"patient_name"`
	MedicalRecordNo string    `json:"medical_record_no"`
	BedID           int64     `json:"bed_id"`
	BedCode         string    `json:"bed_code"`
	WardName        string    `json:"ward_name"`
	RegistrationID  *int64    `json:"registration_id"`
	ReservedFrom    time.Time `json:"reserved_from"`
	ReservedUntil   time.Time `json:"reserved_until"`
	Status          string    `json:"status"`
	Notes           *string   `json:"notes"`
	CreatedAt       time.Time `json:"created_at"`
}

// AdmitRequest menerima pasien rawat inap.
type AdmitRequest struct {
	PatientID            int64   `json:"patient_id" binding:"required,gt=0"`
	ParentRegistrationID *int64  `json:"parent_registration_id"`
	PayerID              int64   `json:"payer_id" binding:"required,gt=0"`
	MemberClass          *string `json:"member_class" binding:"omitempty,max=10"`
	DPJPID               int64   `json:"dpjp_id" binding:"required,gt=0"`
	BedID                int64   `json:"bed_id" binding:"required,gt=0"`
	AdmissionSource      string  `json:"admission_source" binding:"required,oneof=IGD POLI RUJUKAN VK OK TRANSFER"`
	WardClassRight       *string `json:"ward_class_right" binding:"omitempty,max=10"`
	DiagnosisOnAdmit     *string `json:"diagnosis_on_admit"`
	PlannedLOSDays       *int    `json:"planned_los_days" binding:"omitempty,min=1,max=365"`
	SPRINo               *string `json:"spri_no" binding:"omitempty,max=30"`
	SEPNo                *string `json:"sep_no" binding:"omitempty,max=30"`
	ReferralNo           *string `json:"referral_no" binding:"omitempty,max=40"`
	ReferralFrom         *string `json:"referral_from" binding:"omitempty,max=150"`
}

// TransferRequest memindahkan pasien ke bed lain.
type TransferRequest struct {
	BedID  int64   `json:"bed_id" binding:"required,gt=0"`
	Reason string  `json:"reason" binding:"required,oneof=MUTASI NAIK_KELAS TURUN_KELAS ISOLASI KE_ICU DARI_ICU"`
	Notes  *string `json:"notes" binding:"omitempty,max=255"`
}

// DischargePlanRequest menyimpan rencana pulang.
type DischargePlanRequest struct {
	PlannedDate    *string         `json:"planned_date"`
	NeedsHomeCare  bool            `json:"needs_home_care"`
	NeedsEquipment bool            `json:"needs_equipment"`
	EducationGiven bool            `json:"education_given"`
	TransportPlan  *string         `json:"transport_plan" binding:"omitempty,max=100"`
	MedicationPlan *string         `json:"medication_plan"`
	FollowUpPlan   *string         `json:"follow_up_plan"`
	SocialIssues   *string         `json:"social_issues"`
	Checklist      map[string]bool `json:"checklist"`
	Status         string          `json:"status" binding:"required,oneof=DRAFT SIAP"`
}

// DischargePlanResponse adalah rencana pulang.
type DischargePlanResponse struct {
	ID             int64           `json:"id"`
	PlannedDate    *string         `json:"planned_date"`
	NeedsHomeCare  bool            `json:"needs_home_care"`
	NeedsEquipment bool            `json:"needs_equipment"`
	EducationGiven bool            `json:"education_given"`
	TransportPlan  *string         `json:"transport_plan"`
	MedicationPlan *string         `json:"medication_plan"`
	FollowUpPlan   *string         `json:"follow_up_plan"`
	SocialIssues   *string         `json:"social_issues"`
	Checklist      map[string]bool `json:"checklist"`
	Status         string          `json:"status"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// DischargeRequest memulangkan pasien.
type DischargeRequest struct {
	DischargedAt       string  `json:"discharged_at" binding:"required"`
	DischargeType      string  `json:"discharge_type" binding:"required,oneof=SEMBUH MEMBAIK RUJUK PULANG_PAKSA MENINGGAL KABUR PINDAH_RS LAINNYA"`
	DischargeCondition *string `json:"discharge_condition" binding:"omitempty,max=15"`
	DeathAt            *string `json:"death_at"`
}

// CancelRequest membatalkan admisi.
type CancelRequest struct {
	Reason string `json:"reason" binding:"required,min=5,max=255"`
}

// AdmissionQuery filter daftar admisi.
type AdmissionQuery struct {
	Status  string
	WardID  int64
	Search  string
	Page    int
	PerPage int
}

// AssignmentResponse adalah riwayat penempatan bed.
type AssignmentResponse struct {
	ID        int64      `json:"id"`
	BedID     int64      `json:"bed_id"`
	BedCode   string     `json:"bed_code"`
	RoomName  string     `json:"room_name"`
	WardName  string     `json:"ward_name"`
	WardClass string     `json:"ward_class"`
	StartAt   time.Time  `json:"start_at"`
	EndAt     *time.Time `json:"end_at"`
	Reason    string     `json:"reason"`
	Notes     *string    `json:"notes"`
}

// AdmissionResponse adalah representasi admisi.
type AdmissionResponse struct {
	ID                 int64                  `json:"id"`
	AdmissionNo        string                 `json:"admission_no"`
	RegistrationID     int64                  `json:"registration_id"`
	RegistrationNo     string                 `json:"registration_no"`
	PayerName          string                 `json:"payer_name"`
	PatientID          int64                  `json:"patient_id"`
	MedicalRecordNo    string                 `json:"medical_record_no"`
	PatientName        string                 `json:"patient_name"`
	PatientGender      string                 `json:"patient_gender"`
	PatientBirthDate   string                 `json:"patient_birth_date"`
	AdmittedAt         time.Time              `json:"admitted_at"`
	AdmissionSource    string                 `json:"admission_source"`
	DPJPID             *int64                 `json:"dpjp_id"`
	DPJPName           *string                `json:"dpjp_name"`
	WardClassRight     *string                `json:"ward_class_right"`
	WardClassActual    *string                `json:"ward_class_actual"`
	DiagnosisOnAdmit   *string                `json:"diagnosis_on_admit"`
	PlannedLOSDays     *int                   `json:"planned_los_days"`
	LOSDays            int                    `json:"los_days"`
	SPRINo             *string                `json:"spri_no"`
	BedID              *int64                 `json:"bed_id"`
	BedCode            *string                `json:"bed_code"`
	RoomName           *string                `json:"room_name"`
	WardID             *int64                 `json:"ward_id"`
	WardName           *string                `json:"ward_name"`
	WardClass          *string                `json:"ward_class"`
	DischargedAt       *time.Time             `json:"discharged_at"`
	DischargeType      *string                `json:"discharge_type"`
	DischargeCondition *string                `json:"discharge_condition"`
	DeathAt            *time.Time             `json:"death_at"`
	Status             string                 `json:"status"`
	History            []AssignmentResponse   `json:"history,omitempty"`
	DischargePlan      *DischargePlanResponse `json:"discharge_plan,omitempty"`
}

// Package emr_clinical adalah Rekam Medis Elektronik terpadu: worklist nurse station/dokter/rawat inap, tanda vital,
// asesmen dinamis per poli (JSONB), CPPT SOAP multidisiplin dengan supervisi PPDS -> DPJP & tanda tangan elektronik,
// diagnosis ICD-10, tindakan ICD-9-CM, odontogram, refraksi, kurva tumbuh, partograf, konsul antar-poli,
// surat kontrol/SPRI, e-Resep dengan cek alergi & interaksi, dan resume medis pulang.
package emr_clinical

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Template memetakan assessment_templates.
type Template struct {
	ID           int64          `gorm:"primaryKey"`
	Code         string         `gorm:"column:code"`
	Name         string         `gorm:"column:name"`
	Specialty    *string        `gorm:"column:specialty"`
	AssessorType string         `gorm:"column:assessor_type"`
	FormSchema   string         `gorm:"column:form_schema;type:jsonb"`
	Version      int            `gorm:"column:version"`
	IsActive     bool           `gorm:"column:is_active"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Template) TableName() string { return "assessment_templates" }

// Assessment memetakan assessments.
type Assessment struct {
	ID             int64          `gorm:"primaryKey"`
	RegistrationID int64          `gorm:"column:registration_id"`
	PatientID      int64          `gorm:"column:patient_id"`
	TemplateID     int64          `gorm:"column:template_id"`
	AssessorID     *int64         `gorm:"column:assessor_id"`
	AssessorType   string         `gorm:"column:assessor_type"`
	AssessedAt     time.Time      `gorm:"column:assessed_at"`
	Data           string         `gorm:"column:data;type:jsonb"`
	Status         string         `gorm:"column:status"`
	SignedAt       *time.Time     `gorm:"column:signed_at"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Assessment) TableName() string { return "assessments" }

// VitalSign memetakan vital_signs.
type VitalSign struct {
	ID              int64            `gorm:"primaryKey"`
	RegistrationID  int64            `gorm:"column:registration_id"`
	PatientID       int64            `gorm:"column:patient_id"`
	MeasuredAt      time.Time        `gorm:"column:measured_at"`
	Systolic        *int16           `gorm:"column:systolic"`
	Diastolic       *int16           `gorm:"column:diastolic"`
	HeartRate       *int16           `gorm:"column:heart_rate"`
	RespiratoryRate *int16           `gorm:"column:respiratory_rate"`
	TemperatureC    *decimal.Decimal `gorm:"column:temperature_c"`
	SpO2            *int16           `gorm:"column:spo2"`
	GCSEye          *int16           `gorm:"column:gcs_eye"`
	GCSVerbal       *int16           `gorm:"column:gcs_verbal"`
	GCSMotor        *int16           `gorm:"column:gcs_motor"`
	PainScore       *int16           `gorm:"column:pain_score"`
	WeightKg        *decimal.Decimal `gorm:"column:weight_kg"`
	HeightCm        *decimal.Decimal `gorm:"column:height_cm"`
	BloodGlucose    *decimal.Decimal `gorm:"column:blood_glucose"`
	MeasuredBy      *int64           `gorm:"column:measured_by"`
	CreatedAt       time.Time        `gorm:"column:created_at"`
	UpdatedAt       time.Time        `gorm:"column:updated_at"`
	DeletedAt       gorm.DeletedAt   `gorm:"column:deleted_at"`
}

func (VitalSign) TableName() string { return "vital_signs" }

// CPPT memetakan cppt_entries.
type CPPT struct {
	ID             int64          `gorm:"primaryKey"`
	RegistrationID int64          `gorm:"column:registration_id"`
	PatientID      int64          `gorm:"column:patient_id"`
	EntryAt        time.Time      `gorm:"column:entry_at"`
	EntryType      string         `gorm:"column:entry_type"`
	AuthorID       int64          `gorm:"column:author_id"`
	Profession     string         `gorm:"column:profession"`
	Subjective     *string        `gorm:"column:subjective"`
	Objective      *string        `gorm:"column:objective"`
	Assessment     *string        `gorm:"column:assessment"`
	Plan           *string        `gorm:"column:plan"`
	Instruction    *string        `gorm:"column:instruction"`
	VerifiedBy     *int64         `gorm:"column:verified_by"`
	VerifiedAt     *time.Time     `gorm:"column:verified_at"`
	SignedBy       *int64         `gorm:"column:signed_by"`
	SignedAt       *time.Time     `gorm:"column:signed_at"`
	SignatureHash  *string        `gorm:"column:signature_hash"`
	Status         string         `gorm:"column:status"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (CPPT) TableName() string { return "cppt_entries" }

// Supervision memetakan trainee_supervisions.
type Supervision struct {
	ID              int64      `gorm:"primaryKey"`
	RegistrationID  int64      `gorm:"column:registration_id"`
	TraineeID       int64      `gorm:"column:trainee_id"`
	SupervisorID    int64      `gorm:"column:supervisor_id"`
	Scope           string     `gorm:"column:scope"`
	Status          string     `gorm:"column:status"`
	SupervisorNotes *string    `gorm:"column:supervisor_notes"`
	VerifiedAt      *time.Time `gorm:"column:verified_at"`
	VerifiedBy      *int64     `gorm:"column:verified_by"`
	CPPTEntryID     *int64     `gorm:"column:cppt_entry_id"`
	PrescriptionID  *int64     `gorm:"column:prescription_id"`
	SignatureHash   *string    `gorm:"column:signature_hash"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

func (Supervision) TableName() string { return "trainee_supervisions" }

// Diagnosis memetakan diagnoses.
type Diagnosis struct {
	ID             int64          `gorm:"primaryKey"`
	RegistrationID int64          `gorm:"column:registration_id"`
	PatientID      int64          `gorm:"column:patient_id"`
	ICD10ID        int64          `gorm:"column:icd10_id"`
	DiagnosisType  string         `gorm:"column:diagnosis_type"`
	CaseType       string         `gorm:"column:case_type"`
	Notes          *string        `gorm:"column:notes"`
	DiagnosedBy    *int64         `gorm:"column:diagnosed_by"`
	DiagnosedAt    time.Time      `gorm:"column:diagnosed_at"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Diagnosis) TableName() string { return "diagnoses" }

// Procedure memetakan medical_procedures.
type Procedure struct {
	ID             int64           `gorm:"primaryKey"`
	RegistrationID int64           `gorm:"column:registration_id"`
	PatientID      int64           `gorm:"column:patient_id"`
	ICD9CMID       *int64          `gorm:"column:icd9cm_id"`
	PerformedBy    *int64          `gorm:"column:performed_by"`
	PerformedAt    time.Time       `gorm:"column:performed_at"`
	Quantity       decimal.Decimal `gorm:"column:quantity"`
	IsCito         bool            `gorm:"column:is_cito"`
	Findings       *string         `gorm:"column:findings"`
	Notes          *string         `gorm:"column:notes"`
	Status         string          `gorm:"column:status"`
	CreatedAt      time.Time       `gorm:"column:created_at"`
	UpdatedAt      time.Time       `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"column:deleted_at"`
}

func (Procedure) TableName() string { return "medical_procedures" }

// Consult memetakan internal_consults.
type Consult struct {
	ID             int64      `gorm:"primaryKey"`
	RegistrationID int64      `gorm:"column:registration_id"`
	PatientID      int64      `gorm:"column:patient_id"`
	FromDoctorID   int64      `gorm:"column:from_doctor_id"`
	ToPolyclinicID *int64     `gorm:"column:to_polyclinic_id"`
	ToDoctorID     *int64     `gorm:"column:to_doctor_id"`
	Urgency        string     `gorm:"column:urgency"`
	Reason         string     `gorm:"column:reason"`
	Answer         *string    `gorm:"column:answer"`
	Status         string     `gorm:"column:status"`
	RequestedAt    time.Time  `gorm:"column:requested_at"`
	AnsweredAt     *time.Time `gorm:"column:answered_at"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (Consult) TableName() string { return "internal_consults" }

// Letter memetakan control_letters (KONTROL/PRB/SPRI/RUJUKAN_BALIK).
type Letter struct {
	ID             int64          `gorm:"primaryKey"`
	LetterType     string         `gorm:"column:letter_type"`
	LetterNo       string         `gorm:"column:letter_no"`
	BPJSLetterNo   *string        `gorm:"column:bpjs_letter_no"`
	RegistrationID int64          `gorm:"column:registration_id"`
	PatientID      int64          `gorm:"column:patient_id"`
	DoctorID       *int64         `gorm:"column:doctor_id"`
	PolyclinicID   *int64         `gorm:"column:polyclinic_id"`
	LetterDate     time.Time      `gorm:"column:letter_date;type:date"`
	PlannedDate    *time.Time     `gorm:"column:planned_date;type:date"`
	DiagnosisText  *string        `gorm:"column:diagnosis_text"`
	Notes          *string        `gorm:"column:notes"`
	Status         string         `gorm:"column:status"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Letter) TableName() string { return "control_letters" }

// Odontogram memetakan odontogram_records.
type Odontogram struct {
	ID               int64          `gorm:"primaryKey"`
	PatientID        int64          `gorm:"column:patient_id"`
	RegistrationID   int64          `gorm:"column:registration_id"`
	ToothNumber      int16          `gorm:"column:tooth_number"`
	Surface          *string        `gorm:"column:surface"`
	ConditionCode    string         `gorm:"column:condition_code"`
	TreatmentPlanned *string        `gorm:"column:treatment_planned"`
	TreatmentDone    *string        `gorm:"column:treatment_done"`
	Notes            *string        `gorm:"column:notes"`
	RecordedBy       *int64         `gorm:"column:recorded_by"`
	CreatedAt        time.Time      `gorm:"column:created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Odontogram) TableName() string { return "odontogram_records" }

// Refraction memetakan eye_refraction_records.
type Refraction struct {
	ID                int64            `gorm:"primaryKey" json:"id"`
	PatientID         int64            `gorm:"column:patient_id" json:"patient_id"`
	RegistrationID    int64            `gorm:"column:registration_id" json:"registration_id"`
	OdSphere          *decimal.Decimal `gorm:"column:od_sphere" json:"od_sphere"`
	OdCylinder        *decimal.Decimal `gorm:"column:od_cylinder" json:"od_cylinder"`
	OdAxis            *int16           `gorm:"column:od_axis" json:"od_axis"`
	OdAdd             *decimal.Decimal `gorm:"column:od_add" json:"od_add"`
	OdVisus           *string          `gorm:"column:od_visus" json:"od_visus"`
	OdIop             *decimal.Decimal `gorm:"column:od_iop" json:"od_iop"`
	OsSphere          *decimal.Decimal `gorm:"column:os_sphere" json:"os_sphere"`
	OsCylinder        *decimal.Decimal `gorm:"column:os_cylinder" json:"os_cylinder"`
	OsAxis            *int16           `gorm:"column:os_axis" json:"os_axis"`
	OsAdd             *decimal.Decimal `gorm:"column:os_add" json:"os_add"`
	OsVisus           *string          `gorm:"column:os_visus" json:"os_visus"`
	OsIop             *decimal.Decimal `gorm:"column:os_iop" json:"os_iop"`
	PupillaryDistance *decimal.Decimal `gorm:"column:pupillary_distance" json:"pupillary_distance"`
	ColourVision      *string          `gorm:"column:colour_vision" json:"colour_vision"`
	SlitLampFindings  *string          `gorm:"column:slit_lamp_findings" json:"slit_lamp_findings"`
	FundusFindings    *string          `gorm:"column:fundus_findings" json:"fundus_findings"`
	ExaminerID        *int64           `gorm:"column:examiner_id" json:"examiner_id"`
	CreatedAt         time.Time        `gorm:"column:created_at" json:"created_at"`
	UpdatedAt         time.Time        `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt         gorm.DeletedAt   `gorm:"column:deleted_at" json:"-"`
}

func (Refraction) TableName() string { return "eye_refraction_records" }

// Growth memetakan growth_measurements.
type Growth struct {
	ID                  int64            `gorm:"primaryKey"`
	PatientID           int64            `gorm:"column:patient_id"`
	RegistrationID      *int64           `gorm:"column:registration_id"`
	MeasuredAt          time.Time        `gorm:"column:measured_at;type:date"`
	AgeMonths           decimal.Decimal  `gorm:"column:age_months"`
	WeightKg            *decimal.Decimal `gorm:"column:weight_kg"`
	LengthHeightCm      *decimal.Decimal `gorm:"column:length_height_cm"`
	HeadCircumferenceCm *decimal.Decimal `gorm:"column:head_circumference_cm"`
	BMI                 *decimal.Decimal `gorm:"column:bmi"`
	ZWeightForAge       *decimal.Decimal `gorm:"column:z_weight_for_age"`
	ZHeightForAge       *decimal.Decimal `gorm:"column:z_height_for_age"`
	ZWeightForHeight    *decimal.Decimal `gorm:"column:z_weight_for_height"`
	ReferenceStandard   string           `gorm:"column:reference_standard"`
	NutritionStatus     *string          `gorm:"column:nutrition_status"`
	MeasuredBy          *int64           `gorm:"column:measured_by"`
	CreatedAt           time.Time        `gorm:"column:created_at"`
	UpdatedAt           time.Time        `gorm:"column:updated_at"`
	DeletedAt           gorm.DeletedAt   `gorm:"column:deleted_at"`
}

func (Growth) TableName() string { return "growth_measurements" }

// Partograph memetakan partograph_entries.
type Partograph struct {
	ID                   int64            `gorm:"primaryKey" json:"id"`
	RegistrationID       int64            `gorm:"column:registration_id" json:"registration_id"`
	PatientID            int64            `gorm:"column:patient_id" json:"patient_id"`
	ObservedAt           time.Time        `gorm:"column:observed_at" json:"observed_at"`
	FetalHeartRate       *int16           `gorm:"column:fetal_heart_rate" json:"fetal_heart_rate"`
	AmnioticFluid        *string          `gorm:"column:amniotic_fluid" json:"amniotic_fluid"`
	CervicalDilatationCm *decimal.Decimal `gorm:"column:cervical_dilatation_cm" json:"cervical_dilatation_cm"`
	HeadDescent          *int16           `gorm:"column:head_descent" json:"head_descent"`
	ContractionsPer10Min *int16           `gorm:"column:contractions_per_10min" json:"contractions_per_10min"`
	ContractionDuration  *int16           `gorm:"column:contraction_duration_sec" json:"contraction_duration_sec"`
	MaternalPulse        *int16           `gorm:"column:maternal_pulse" json:"maternal_pulse"`
	MaternalBpSys        *int16           `gorm:"column:maternal_bp_sys" json:"maternal_bp_sys"`
	MaternalBpDia        *int16           `gorm:"column:maternal_bp_dia" json:"maternal_bp_dia"`
	MaternalTempC        *decimal.Decimal `gorm:"column:maternal_temp_c" json:"maternal_temp_c"`
	RecordedBy           *int64           `gorm:"column:recorded_by" json:"recorded_by"`
	CreatedAt            time.Time        `gorm:"column:created_at" json:"created_at"`
	UpdatedAt            time.Time        `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt            gorm.DeletedAt   `gorm:"column:deleted_at" json:"-"`
}

func (Partograph) TableName() string { return "partograph_entries" }

// Allergy memetakan patient_allergies.
type Allergy struct {
	ID           int64          `gorm:"primaryKey"`
	PatientID    int64          `gorm:"column:patient_id"`
	AllergenType string         `gorm:"column:allergen_type"`
	DrugID       *int64         `gorm:"column:drug_id"`
	AllergenName string         `gorm:"column:allergen_name"`
	Reaction     *string        `gorm:"column:reaction"`
	Severity     *string        `gorm:"column:severity"`
	VerifiedBy   *int64         `gorm:"column:verified_by"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Allergy) TableName() string { return "patient_allergies" }

// Prescription memetakan prescriptions.
type Prescription struct {
	ID                 int64            `gorm:"primaryKey"`
	RxNo               string           `gorm:"column:rx_no"`
	RegistrationID     int64            `gorm:"column:registration_id"`
	PatientID          int64            `gorm:"column:patient_id"`
	DoctorID           int64            `gorm:"column:doctor_id"`
	DepotID            *int64           `gorm:"column:depot_id"`
	RxType             string           `gorm:"column:rx_type"`
	IsCito             bool             `gorm:"column:is_cito"`
	WeightKg           *decimal.Decimal `gorm:"column:weight_kg"`
	CDSSAlerts         *string          `gorm:"column:cdss_alerts;type:jsonb"`
	CDSSOverrideReason *string          `gorm:"column:cdss_override_reason"`
	Status             string           `gorm:"column:status"`
	PrescribedAt       time.Time        `gorm:"column:prescribed_at"`
	Notes              *string          `gorm:"column:notes"`
	CreatedAt          time.Time        `gorm:"column:created_at"`
	UpdatedAt          time.Time        `gorm:"column:updated_at"`
	DeletedAt          gorm.DeletedAt   `gorm:"column:deleted_at"`
}

func (Prescription) TableName() string { return "prescriptions" }

// PrescriptionItem memetakan prescription_items (non-racikan).
type PrescriptionItem struct {
	ID             int64            `gorm:"primaryKey"`
	PrescriptionID int64            `gorm:"column:prescription_id"`
	DrugID         int64            `gorm:"column:drug_id"`
	Qty            decimal.Decimal  `gorm:"column:qty"`
	DoseValue      *decimal.Decimal `gorm:"column:dose_value"`
	DoseUnit       *string          `gorm:"column:dose_unit"`
	Frequency      *string          `gorm:"column:frequency"`
	Route          *string          `gorm:"column:route"`
	DurationDays   *int             `gorm:"column:duration_days"`
	Instruction    *string          `gorm:"column:instruction"`
	IsPRN          bool             `gorm:"column:is_prn"`
	Status         string           `gorm:"column:status"`
	CreatedAt      time.Time        `gorm:"column:created_at"`
	UpdatedAt      time.Time        `gorm:"column:updated_at"`
}

func (PrescriptionItem) TableName() string { return "prescription_items" }

// Resume memetakan medical_resumes.
type Resume struct {
	ID                   int64          `gorm:"primaryKey"`
	RegistrationID       int64          `gorm:"column:registration_id"`
	AdmissionID          *int64         `gorm:"column:admission_id"`
	PatientID            int64          `gorm:"column:patient_id"`
	DPJPID               *int64         `gorm:"column:dpjp_id"`
	AnamnesisSummary     *string        `gorm:"column:anamnesis_summary"`
	PhysicalFindings     *string        `gorm:"column:physical_findings"`
	SupportingResults    *string        `gorm:"column:supporting_results"`
	TherapyGiven         *string        `gorm:"column:therapy_given"`
	HospitalCourse       *string        `gorm:"column:hospital_course"`
	DischargeCondition   *string        `gorm:"column:discharge_condition"`
	DischargeMedications *string        `gorm:"column:discharge_medications"`
	FollowUpPlan         *string        `gorm:"column:follow_up_plan"`
	PatientEducation     *string        `gorm:"column:patient_education"`
	Status               string         `gorm:"column:status"`
	SignedAt             *time.Time     `gorm:"column:signed_at"`
	SignedBy             *int64         `gorm:"column:signed_by"`
	SignatureHash        *string        `gorm:"column:signature_hash"`
	CreatedAt            time.Time      `gorm:"column:created_at"`
	UpdatedAt            time.Time      `gorm:"column:updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Resume) TableName() string { return "medical_resumes" }

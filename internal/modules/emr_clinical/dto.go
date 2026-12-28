package emr_clinical

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// WorklistQuery filter worklist klinis.
type WorklistQuery struct {
	Mode         string // NURSE | DOKTER | RANAP | ALL
	Date         time.Time
	PolyclinicID int64
	DoctorID     int64
	WardID       int64
	Search       string
	Page         int
	PerPage      int
}

// WorklistItem adalah satu kunjungan di worklist.
type WorklistItem struct {
	RegistrationID  int64      `json:"registration_id"`
	RegistrationNo  string     `json:"registration_no"`
	RegistrationAt  time.Time  `json:"registration_at"`
	VisitType       string     `json:"visit_type"`
	Status          string     `json:"status"`
	PatientID       int64      `json:"patient_id"`
	MedicalRecordNo string     `json:"medical_record_no"`
	PatientName     string     `json:"patient_name"`
	Gender          string     `json:"gender"`
	BirthDate       time.Time  `json:"birth_date"`
	PolyclinicID    *int64     `json:"polyclinic_id"`
	PolyclinicName  *string    `json:"polyclinic_name"`
	DoctorID        *int64     `json:"doctor_id"`
	DoctorName      *string    `json:"doctor_name"`
	PayerName       string     `json:"payer_name"`
	TicketID        *int64     `json:"ticket_id"`
	TicketNo        *string    `json:"ticket_no"`
	TicketStatus    *string    `json:"ticket_status"`
	TicketStage     *string    `json:"ticket_stage"`
	Priority        *int16     `json:"priority"`
	TriageColor     *string    `json:"triage_color"`
	AdmissionID     *int64     `json:"admission_id"`
	BedCode         *string    `json:"bed_code"`
	WardName        *string    `json:"ward_name"`
	AllergyCount    int        `json:"allergy_count"`
	DraftCount      int        `json:"draft_count"`
	LastVitalAt     *time.Time `json:"last_vital_at"`
}

// Context adalah ringkasan klinis untuk workspace RME.
type Context struct {
	Registration   WorklistItem    `json:"registration"`
	Age            string          `json:"age"`
	BloodType      *string         `json:"blood_type"`
	AllergySummary *string         `json:"allergy_summary"`
	Allergies      []AllergyRow    `json:"allergies"`
	LatestVital    *VitalRow       `json:"latest_vital"`
	NurseTemplate  *TemplateRow    `json:"nurse_template"`
	DoctorTemplate *TemplateRow    `json:"doctor_template"`
	Specialty      string          `json:"specialty"` // ODONTOGRAM | REFRAKSI_MATA | ANAK | OBGYN | ... (widget khusus)
	PreviousVisits []PreviousVisit `json:"previous_visits"`
	Staff          StaffInfo       `json:"staff"`
	SupervisorID   *int64          `json:"supervisor_id"` // DPJP kunjungan
	AdmissionID    *int64          `json:"admission_id"`
}

// StaffInfo adalah identitas pengguna klinis yang sedang login.
type StaffInfo struct {
	EmployeeID int64  `json:"employee_id"`
	DoctorID   *int64 `json:"doctor_id"`
	Name       string `json:"name"`
	Profession string `json:"profession"`
	IsTrainee  bool   `json:"is_trainee"`
}

// PreviousVisit kunjungan sebelumnya beserta diagnosis primer.
type PreviousVisit struct {
	RegistrationID int64     `json:"registration_id"`
	RegistrationNo string    `json:"registration_no"`
	RegistrationAt time.Time `json:"registration_at"`
	VisitType      string    `json:"visit_type"`
	Polyclinic     *string   `json:"polyclinic"`
	Doctor         *string   `json:"doctor"`
	Diagnosis      *string   `json:"diagnosis"`
}

// TemplateRow template asesmen.
type TemplateRow struct {
	ID           int64           `json:"id"`
	Code         string          `json:"code"`
	Name         string          `json:"name"`
	AssessorType string          `json:"assessor_type"`
	Version      int             `json:"version"`
	FormSchema   json.RawMessage `json:"form_schema"`
}

// AllergyRow alergi pasien.
type AllergyRow struct {
	ID           int64   `json:"id"`
	AllergenType string  `json:"allergen_type"`
	DrugID       *int64  `json:"drug_id"`
	AllergenName string  `json:"allergen_name"`
	Reaction     *string `json:"reaction"`
	Severity     *string `json:"severity"`
}

// AllergyRequest menambah alergi.
type AllergyRequest struct {
	AllergenType string  `json:"allergen_type" binding:"required,oneof=OBAT MAKANAN LATEKS LINGKUNGAN LAINNYA"`
	DrugID       *int64  `json:"drug_id"`
	AllergenName string  `json:"allergen_name" binding:"required,min=2,max=150"`
	Reaction     *string `json:"reaction" binding:"omitempty,max=200"`
	Severity     *string `json:"severity" binding:"omitempty,oneof=RINGAN SEDANG BERAT ANAFILAKSIS"`
}

// VitalRequest input tanda vital.
type VitalRequest struct {
	MeasuredAt      *string          `json:"measured_at"`
	Systolic        *int16           `json:"systolic" binding:"omitempty,min=30,max=300"`
	Diastolic       *int16           `json:"diastolic" binding:"omitempty,min=10,max=200"`
	HeartRate       *int16           `json:"heart_rate" binding:"omitempty,min=10,max=300"`
	RespiratoryRate *int16           `json:"respiratory_rate" binding:"omitempty,min=2,max=80"`
	TemperatureC    *decimal.Decimal `json:"temperature_c"`
	SpO2            *int16           `json:"spo2" binding:"omitempty,min=0,max=100"`
	GCSEye          *int16           `json:"gcs_eye" binding:"omitempty,min=1,max=4"`
	GCSVerbal       *int16           `json:"gcs_verbal" binding:"omitempty,min=1,max=5"`
	GCSMotor        *int16           `json:"gcs_motor" binding:"omitempty,min=1,max=6"`
	PainScore       *int16           `json:"pain_score" binding:"omitempty,min=0,max=10"`
	WeightKg        *decimal.Decimal `json:"weight_kg"`
	HeightCm        *decimal.Decimal `json:"height_cm"`
	BloodGlucose    *decimal.Decimal `json:"blood_glucose"`
}

// VitalRow tanda vital tersimpan.
type VitalRow struct {
	ID              int64            `json:"id"`
	MeasuredAt      time.Time        `json:"measured_at"`
	Systolic        *int16           `json:"systolic"`
	Diastolic       *int16           `json:"diastolic"`
	HeartRate       *int16           `json:"heart_rate"`
	RespiratoryRate *int16           `json:"respiratory_rate"`
	TemperatureC    *decimal.Decimal `json:"temperature_c"`
	SpO2            *int16           `json:"spo2"`
	GCSEye          *int16           `json:"gcs_eye"`
	GCSVerbal       *int16           `json:"gcs_verbal"`
	GCSMotor        *int16           `json:"gcs_motor"`
	PainScore       *int16           `json:"pain_score"`
	WeightKg        *decimal.Decimal `json:"weight_kg"`
	HeightCm        *decimal.Decimal `json:"height_cm"`
	BloodGlucose    *decimal.Decimal `json:"blood_glucose"`
	BMI             *decimal.Decimal `json:"bmi"`
	GCSTotal        *int16           `json:"gcs_total"`
	MeasuredByName  *string          `json:"measured_by_name"`
	Warnings        []string         `json:"warnings" gorm:"-"`
}

// AssessmentRequest menyimpan asesmen dinamis (DRAFT); finalize terpisah.
type AssessmentRequest struct {
	TemplateCode string          `json:"template_code" binding:"required,max=40"`
	Data         json.RawMessage `json:"data" binding:"required"`
	Finalize     bool            `json:"finalize"`
}

// AssessmentRow asesmen tersimpan.
type AssessmentRow struct {
	ID           int64           `json:"id"`
	TemplateID   int64           `json:"template_id"`
	TemplateCode string          `json:"template_code"`
	TemplateName string          `json:"template_name"`
	AssessorType string          `json:"assessor_type"`
	AssessorName *string         `json:"assessor_name"`
	AssessedAt   time.Time       `json:"assessed_at"`
	Data         json.RawMessage `json:"data"`
	Status       string          `json:"status"`
	SignedAt     *time.Time      `json:"signed_at"`
}

// CPPTRequest entri CPPT (SOAP).
type CPPTRequest struct {
	EntryType   string  `json:"entry_type" binding:"omitempty,oneof=CPPT VISITE SERAH_TERIMA KONSUL"`
	EntryAt     *string `json:"entry_at"`
	Subjective  *string `json:"subjective"`
	Objective   *string `json:"objective"`
	Assessment  *string `json:"assessment"`
	Plan        *string `json:"plan"`
	Instruction *string `json:"instruction"`
	// Draft: simpan tanpa tanda tangan. PPDS/Koas selalu draft sampai diverifikasi DPJP.
	Draft        bool   `json:"draft"`
	SupervisorID *int64 `json:"supervisor_id"`
}

// CPPTRow entri CPPT tersimpan.
type CPPTRow struct {
	ID             int64      `json:"id"`
	RegistrationID int64      `json:"registration_id"`
	EntryAt        time.Time  `json:"entry_at"`
	EntryType      string     `json:"entry_type"`
	AuthorID       int64      `json:"author_id"`
	AuthorName     string     `json:"author_name"`
	Profession     string     `json:"profession"`
	Subjective     *string    `json:"subjective"`
	Objective      *string    `json:"objective"`
	Assessment     *string    `json:"assessment"`
	Plan           *string    `json:"plan"`
	Instruction    *string    `json:"instruction"`
	Status         string     `json:"status"`
	VerifiedByName *string    `json:"verified_by_name"`
	VerifiedAt     *time.Time `json:"verified_at"`
	SignedAt       *time.Time `json:"signed_at"`
	SignatureHash  *string    `json:"signature_hash"`
}

// SupervisionRow antrean verifikasi DPJP.
type SupervisionRow struct {
	ID              int64      `json:"id"`
	RegistrationID  int64      `json:"registration_id"`
	RegistrationNo  string     `json:"registration_no"`
	PatientName     string     `json:"patient_name"`
	MedicalRecordNo string     `json:"medical_record_no"`
	TraineeName     string     `json:"trainee_name"`
	SupervisorID    int64      `json:"supervisor_id"`
	SupervisorName  string     `json:"supervisor_name"`
	Scope           string     `json:"scope"`
	Status          string     `json:"status"`
	SupervisorNotes *string    `json:"supervisor_notes"`
	CPPTEntryID     *int64     `json:"cppt_entry_id"`
	PrescriptionID  *int64     `json:"prescription_id"`
	CreatedAt       time.Time  `json:"created_at"`
	VerifiedAt      *time.Time `json:"verified_at"`
	CPPT            *CPPTRow   `json:"cppt,omitempty" gorm:"-"`
	Prescription    *RxRow     `json:"prescription,omitempty" gorm:"-"`
}

// VerifyRequest keputusan DPJP.
type VerifyRequest struct {
	Decision string  `json:"decision" binding:"required,oneof=DISETUJUI REVISI DITOLAK"`
	Notes    *string `json:"notes" binding:"omitempty,max=2000"`
	// Koreksi isi SOAP oleh DPJP sebelum menyetujui (opsional).
	Assessment *string `json:"assessment"`
	Plan       *string `json:"plan"`
}

// DiagnosisRequest input diagnosis ICD-10.
type DiagnosisRequest struct {
	ICD10ID       int64   `json:"icd10_id" binding:"required,gt=0"`
	DiagnosisType string  `json:"diagnosis_type" binding:"required,oneof=PRIMER SEKUNDER KOMPLIKASI MASUK KERJA AKHIR"`
	CaseType      string  `json:"case_type" binding:"omitempty,oneof=BARU LAMA"`
	Notes         *string `json:"notes" binding:"omitempty,max=255"`
}

// DiagnosisRow diagnosis tersimpan.
type DiagnosisRow struct {
	ID            int64     `json:"id"`
	ICD10ID       int64     `json:"icd10_id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	DiagnosisType string    `json:"diagnosis_type"`
	CaseType      string    `json:"case_type"`
	Notes         *string   `json:"notes"`
	DiagnosedBy   *string   `json:"diagnosed_by"`
	DiagnosedAt   time.Time `json:"diagnosed_at"`
}

// ProcedureRequest input tindakan ICD-9-CM.
type ProcedureRequest struct {
	ICD9CMID    int64            `json:"icd9cm_id" binding:"required,gt=0"`
	PerformedAt *string          `json:"performed_at"`
	Quantity    *decimal.Decimal `json:"quantity"`
	IsCito      bool             `json:"is_cito"`
	Findings    *string          `json:"findings"`
	Notes       *string          `json:"notes" binding:"omitempty,max=255"`
}

// ProcedureRow tindakan tersimpan.
type ProcedureRow struct {
	ID          int64           `json:"id"`
	ICD9CMID    *int64          `json:"icd9cm_id"`
	Code        *string         `json:"code"`
	Name        *string         `json:"name"`
	PerformedAt time.Time       `json:"performed_at"`
	PerformedBy *string         `json:"performed_by"`
	Quantity    decimal.Decimal `json:"quantity"`
	IsCito      bool            `json:"is_cito"`
	Findings    *string         `json:"findings"`
	Notes       *string         `json:"notes"`
	Status      string          `json:"status"`
}

// CodeRow item lookup ICD.
type CodeRow struct {
	ID     int64   `json:"id"`
	Code   string  `json:"code"`
	NameEn string  `json:"name_en"`
	NameID *string `json:"name_id"`
}

// OdontogramRequest kondisi satu gigi/permukaan.
type OdontogramRequest struct {
	ToothNumber      int16   `json:"tooth_number" binding:"required"`
	Surface          *string `json:"surface" binding:"omitempty,oneof=M D O B L P I WHOLE"`
	ConditionCode    string  `json:"condition_code" binding:"required,max=15"`
	TreatmentPlanned *string `json:"treatment_planned" binding:"omitempty,max=150"`
	TreatmentDone    *string `json:"treatment_done" binding:"omitempty,max=150"`
	Notes            *string `json:"notes" binding:"omitempty,max=255"`
}

// OdontogramRow kondisi gigi (terkini per gigi+permukaan untuk pasien).
type OdontogramRow struct {
	ID               int64     `json:"id"`
	RegistrationID   int64     `json:"registration_id"`
	ToothNumber      int16     `json:"tooth_number"`
	Surface          *string   `json:"surface"`
	ConditionCode    string    `json:"condition_code"`
	TreatmentPlanned *string   `json:"treatment_planned"`
	TreatmentDone    *string   `json:"treatment_done"`
	Notes            *string   `json:"notes"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// RefractionRequest pemeriksaan refraksi.
type RefractionRequest struct {
	OdSphere          *decimal.Decimal `json:"od_sphere"`
	OdCylinder        *decimal.Decimal `json:"od_cylinder"`
	OdAxis            *int16           `json:"od_axis" binding:"omitempty,min=0,max=180"`
	OdAdd             *decimal.Decimal `json:"od_add"`
	OdVisus           *string          `json:"od_visus" binding:"omitempty,max=12"`
	OdIop             *decimal.Decimal `json:"od_iop"`
	OsSphere          *decimal.Decimal `json:"os_sphere"`
	OsCylinder        *decimal.Decimal `json:"os_cylinder"`
	OsAxis            *int16           `json:"os_axis" binding:"omitempty,min=0,max=180"`
	OsAdd             *decimal.Decimal `json:"os_add"`
	OsVisus           *string          `json:"os_visus" binding:"omitempty,max=12"`
	OsIop             *decimal.Decimal `json:"os_iop"`
	PupillaryDistance *decimal.Decimal `json:"pupillary_distance"`
	ColourVision      *string          `json:"colour_vision" binding:"omitempty,max=30"`
	SlitLampFindings  *string          `json:"slit_lamp_findings"`
	FundusFindings    *string          `json:"fundus_findings"`
}

// GrowthRequest pengukuran pertumbuhan anak.
type GrowthRequest struct {
	MeasuredAt          *string          `json:"measured_at"`
	WeightKg            *decimal.Decimal `json:"weight_kg"`
	LengthHeightCm      *decimal.Decimal `json:"length_height_cm"`
	HeadCircumferenceCm *decimal.Decimal `json:"head_circumference_cm"`
	ZWeightForAge       *decimal.Decimal `json:"z_weight_for_age"`
	ZHeightForAge       *decimal.Decimal `json:"z_height_for_age"`
	ZWeightForHeight    *decimal.Decimal `json:"z_weight_for_height"`
	ReferenceStandard   string           `json:"reference_standard" binding:"omitempty,oneof=WHO CDC"`
}

// GrowthRow pengukuran tersimpan.
type GrowthRow struct {
	ID                  int64            `json:"id"`
	MeasuredAt          time.Time        `json:"measured_at"`
	AgeMonths           decimal.Decimal  `json:"age_months"`
	WeightKg            *decimal.Decimal `json:"weight_kg"`
	LengthHeightCm      *decimal.Decimal `json:"length_height_cm"`
	HeadCircumferenceCm *decimal.Decimal `json:"head_circumference_cm"`
	BMI                 *decimal.Decimal `json:"bmi"`
	ZWeightForAge       *decimal.Decimal `json:"z_weight_for_age"`
	ZHeightForAge       *decimal.Decimal `json:"z_height_for_age"`
	ZWeightForHeight    *decimal.Decimal `json:"z_weight_for_height"`
	ReferenceStandard   string           `json:"reference_standard"`
	NutritionStatus     *string          `json:"nutrition_status"`
}

// PartographRequest observasi partograf.
type PartographRequest struct {
	ObservedAt           *string          `json:"observed_at"`
	FetalHeartRate       *int16           `json:"fetal_heart_rate" binding:"omitempty,min=50,max=250"`
	AmnioticFluid        *string          `json:"amniotic_fluid" binding:"omitempty,oneof=I M C A B"`
	CervicalDilatationCm *decimal.Decimal `json:"cervical_dilatation_cm"`
	HeadDescent          *int16           `json:"head_descent" binding:"omitempty,min=0,max=5"`
	ContractionsPer10Min *int16           `json:"contractions_per_10min" binding:"omitempty,min=0,max=10"`
	ContractionDuration  *int16           `json:"contraction_duration_sec" binding:"omitempty,min=0,max=180"`
	MaternalPulse        *int16           `json:"maternal_pulse"`
	MaternalBpSys        *int16           `json:"maternal_bp_sys"`
	MaternalBpDia        *int16           `json:"maternal_bp_dia"`
	MaternalTempC        *decimal.Decimal `json:"maternal_temp_c"`
}

// ConsultRequest konsul antar-poli.
type ConsultRequest struct {
	ToPolyclinicID *int64 `json:"to_polyclinic_id"`
	ToDoctorID     *int64 `json:"to_doctor_id"`
	Urgency        string `json:"urgency" binding:"omitempty,oneof=ROUTINE URGENT CITO"`
	Reason         string `json:"reason" binding:"required,min=5"`
}

// ConsultAnswerRequest jawaban konsul.
type ConsultAnswerRequest struct {
	Decision string `json:"decision" binding:"required,oneof=DIJAWAB DITOLAK"`
	Answer   string `json:"answer" binding:"required,min=5"`
}

// ConsultRow konsul.
type ConsultRow struct {
	ID              int64      `json:"id"`
	RegistrationID  int64      `json:"registration_id"`
	RegistrationNo  string     `json:"registration_no"`
	PatientName     string     `json:"patient_name"`
	MedicalRecordNo string     `json:"medical_record_no"`
	FromDoctorName  string     `json:"from_doctor_name"`
	ToPolyclinic    *string    `json:"to_polyclinic"`
	ToDoctorID      *int64     `json:"to_doctor_id"`
	ToDoctorName    *string    `json:"to_doctor_name"`
	Urgency         string     `json:"urgency"`
	Reason          string     `json:"reason"`
	Answer          *string    `json:"answer"`
	Status          string     `json:"status"`
	RequestedAt     time.Time  `json:"requested_at"`
	AnsweredAt      *time.Time `json:"answered_at"`
}

// LetterRequest surat kontrol / SPRI / PRB / rujukan balik.
type LetterRequest struct {
	LetterType    string  `json:"letter_type" binding:"required,oneof=KONTROL PRB SPRI RUJUKAN_BALIK"`
	PolyclinicID  *int64  `json:"polyclinic_id"`
	DoctorID      *int64  `json:"doctor_id"`
	PlannedDate   *string `json:"planned_date"`
	DiagnosisText *string `json:"diagnosis_text" binding:"omitempty,max=255"`
	Notes         *string `json:"notes"`
	BPJSLetterNo  *string `json:"bpjs_letter_no" binding:"omitempty,max=40"`
	Remind        bool    `json:"remind"` // jadwalkan pengingat WhatsApp untuk surat kontrol
}

// LetterRow surat tersimpan.
type LetterRow struct {
	ID            int64      `json:"id"`
	LetterType    string     `json:"letter_type"`
	LetterNo      string     `json:"letter_no"`
	BPJSLetterNo  *string    `json:"bpjs_letter_no"`
	LetterDate    time.Time  `json:"letter_date"`
	PlannedDate   *time.Time `json:"planned_date"`
	Polyclinic    *string    `json:"polyclinic"`
	Doctor        *string    `json:"doctor"`
	DiagnosisText *string    `json:"diagnosis_text"`
	Notes         *string    `json:"notes"`
	Status        string     `json:"status"`
}

// DrugRow lookup obat untuk e-Resep.
type DrugRow struct {
	ID            int64            `json:"id"`
	Code          string           `json:"code"`
	Name          string           `json:"name"`
	GenericName   *string          `json:"generic_name"`
	DosageForm    *string          `json:"dosage_form"`
	StrengthValue *decimal.Decimal `json:"strength_value"`
	StrengthUnit  *string          `json:"strength_unit"`
	BaseUnit      string           `json:"base_unit"`
	FormularyType string           `json:"formulary_type"`
	DrugClass     string           `json:"drug_class"`
	IsHighAlert   bool             `json:"is_high_alert"`
	IsLasa        bool             `json:"is_lasa"`
	SellingPrice  decimal.Decimal  `json:"selling_price"`
}

// RxItemRequest satu obat non-racikan.
type RxItemRequest struct {
	DrugID       int64            `json:"drug_id" binding:"required,gt=0"`
	Qty          decimal.Decimal  `json:"qty" binding:"required"`
	DoseValue    *decimal.Decimal `json:"dose_value"`
	DoseUnit     *string          `json:"dose_unit" binding:"omitempty,max=15"`
	Frequency    *string          `json:"frequency" binding:"omitempty,max=30"`
	Route        *string          `json:"route" binding:"omitempty,max=20"`
	DurationDays *int             `json:"duration_days" binding:"omitempty,min=1,max=365"`
	Instruction  *string          `json:"instruction" binding:"omitempty,max=200"`
	IsPRN        bool             `json:"is_prn"`
}

// RxRequest e-Resep.
type RxRequest struct {
	RxType         string           `json:"rx_type" binding:"omitempty,oneof=RAWAT_JALAN RAWAT_INAP IGD PULANG PRB KEMOTERAPI OPERASI"`
	IsCito         bool             `json:"is_cito"`
	WeightKg       *decimal.Decimal `json:"weight_kg"`
	Notes          *string          `json:"notes"`
	OverrideReason *string          `json:"override_reason" binding:"omitempty,max=255"`
	SupervisorID   *int64           `json:"supervisor_id"`
	Items          []RxItemRequest  `json:"items" binding:"required,min=1,dive"`
}

// CDSSAlert peringatan keamanan resep.
type CDSSAlert struct {
	Type     string `json:"type"` // ALERGI | INTERAKSI | DUPLIKASI | HIGH_ALERT
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Blocking bool   `json:"blocking"`
}

// RxItemRow item resep tersimpan.
type RxItemRow struct {
	ID           int64            `json:"id"`
	DrugID       int64            `json:"drug_id"`
	DrugName     string           `json:"drug_name"`
	BaseUnit     string           `json:"base_unit"`
	Qty          decimal.Decimal  `json:"qty"`
	DoseValue    *decimal.Decimal `json:"dose_value"`
	DoseUnit     *string          `json:"dose_unit"`
	Frequency    *string          `json:"frequency"`
	Route        *string          `json:"route"`
	DurationDays *int             `json:"duration_days"`
	Instruction  *string          `json:"instruction"`
	IsPRN        bool             `json:"is_prn"`
	IsHighAlert  bool             `json:"is_high_alert"`
	Status       string           `json:"status"`
}

// RxRow e-Resep tersimpan.
type RxRow struct {
	ID                 int64           `json:"id"`
	RxNo               string          `json:"rx_no"`
	RegistrationID     int64           `json:"registration_id"`
	RxType             string          `json:"rx_type"`
	IsCito             bool            `json:"is_cito"`
	DoctorName         string          `json:"doctor_name"`
	Status             string          `json:"status"`
	PrescribedAt       time.Time       `json:"prescribed_at"`
	Notes              *string         `json:"notes"`
	CDSSAlerts         json.RawMessage `json:"cdss_alerts"`
	CDSSOverrideReason *string         `json:"cdss_override_reason"`
	Items              []RxItemRow     `json:"items" gorm:"-"`
}

// ResumeRequest resume medis.
type ResumeRequest struct {
	AnamnesisSummary     *string `json:"anamnesis_summary"`
	PhysicalFindings     *string `json:"physical_findings"`
	SupportingResults    *string `json:"supporting_results"`
	TherapyGiven         *string `json:"therapy_given"`
	HospitalCourse       *string `json:"hospital_course"`
	DischargeCondition   *string `json:"discharge_condition" binding:"omitempty,max=100"`
	DischargeMedications *string `json:"discharge_medications"`
	FollowUpPlan         *string `json:"follow_up_plan"`
	PatientEducation     *string `json:"patient_education"`
	Finalize             bool    `json:"finalize"`
}

// ResumeRow resume medis + diagnosis & tindakan untuk dicetak.
type ResumeRow struct {
	ID                   int64          `json:"id"`
	RegistrationID       int64          `json:"registration_id"`
	AdmissionID          *int64         `json:"admission_id"`
	DPJPName             *string        `json:"dpjp_name"`
	AnamnesisSummary     *string        `json:"anamnesis_summary"`
	PhysicalFindings     *string        `json:"physical_findings"`
	SupportingResults    *string        `json:"supporting_results"`
	TherapyGiven         *string        `json:"therapy_given"`
	HospitalCourse       *string        `json:"hospital_course"`
	DischargeCondition   *string        `json:"discharge_condition"`
	DischargeMedications *string        `json:"discharge_medications"`
	FollowUpPlan         *string        `json:"follow_up_plan"`
	PatientEducation     *string        `json:"patient_education"`
	Status               string         `json:"status"`
	SignedAt             *time.Time     `json:"signed_at"`
	SignatureHash        *string        `json:"signature_hash"`
	Diagnoses            []DiagnosisRow `json:"diagnoses" gorm:"-"`
	Procedures           []ProcedureRow `json:"procedures" gorm:"-"`
}

// FinishRequest menyelesaikan pemeriksaan dokter rawat jalan.
type FinishRequest struct {
	Next string `json:"next" binding:"required,oneof=FARMASI KASIR SELESAI"`
}

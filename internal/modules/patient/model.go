// Package patient adalah EMPI (Enterprise Master Patient Index): registrasi pasien baru/lama, No. RM otomatis,
// penjamin pasien, dokumen OCR, deteksi & merge duplikasi No. RM, serta pencetakan gelang barcode/RFID.
package patient

import (
	"time"

	"gorm.io/gorm"
)

// Patient memetakan tabel patients.
type Patient struct {
	ID               int64          `gorm:"primaryKey"`
	MedicalRecordNo  string         `gorm:"column:medical_record_no"`
	NIK              *string        `gorm:"column:nik"`
	BPJSCardNo       *string        `gorm:"column:bpjs_card_no"`
	IHSPatientID     *string        `gorm:"column:ihs_patient_id"`
	FullName         string         `gorm:"column:full_name"`
	Gender           string         `gorm:"column:gender"`
	BirthPlace       *string        `gorm:"column:birth_place"`
	BirthDate        time.Time      `gorm:"column:birth_date;type:date"`
	BloodType        *string        `gorm:"column:blood_type"`
	Rhesus           *string        `gorm:"column:rhesus"`
	Religion         *string        `gorm:"column:religion"`
	MaritalStatus    *string        `gorm:"column:marital_status"`
	Education        *string        `gorm:"column:education"`
	Occupation       *string        `gorm:"column:occupation"`
	Nationality      string         `gorm:"column:nationality"`
	MotherName       *string        `gorm:"column:mother_name"`
	Address          *string        `gorm:"column:address"`
	RT               *string        `gorm:"column:rt"`
	RW               *string        `gorm:"column:rw"`
	VillageCode      *string        `gorm:"column:village_code"`
	DistrictCode     *string        `gorm:"column:district_code"`
	CityCode         *string        `gorm:"column:city_code"`
	ProvinceCode     *string        `gorm:"column:province_code"`
	VillageName      *string        `gorm:"column:village_name"`
	DistrictName     *string        `gorm:"column:district_name"`
	CityName         *string        `gorm:"column:city_name"`
	ProvinceName     *string        `gorm:"column:province_name"`
	PostalCode       *string        `gorm:"column:postal_code"`
	Phone            *string        `gorm:"column:phone"`
	WhatsappNo       *string        `gorm:"column:whatsapp_no"`
	Email            *string        `gorm:"column:email"`
	GuardianName     *string        `gorm:"column:guardian_name"`
	GuardianRelation *string        `gorm:"column:guardian_relation"`
	GuardianPhone    *string        `gorm:"column:guardian_phone"`
	PhotoPath        *string        `gorm:"column:photo_path"`
	AllergySummary   *string        `gorm:"column:allergy_summary"`
	BarcodeValue     *string        `gorm:"column:barcode_value"`
	RFIDTag          *string        `gorm:"column:rfid_tag"`
	IsVIP            bool           `gorm:"column:is_vip"`
	IsDeceased       bool           `gorm:"column:is_deceased"`
	DeceasedAt       *time.Time     `gorm:"column:deceased_at"`
	Status           string         `gorm:"column:status"`
	MergedIntoID     *int64         `gorm:"column:merged_into_id"`
	CreatedAt        time.Time      `gorm:"column:created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName memetakan ke tabel patients.
func (Patient) TableName() string { return "patients" }

// Insurance memetakan tabel patient_insurances.
type Insurance struct {
	ID          int64          `gorm:"primaryKey"`
	PatientID   int64          `gorm:"column:patient_id"`
	PayerID     int64          `gorm:"column:payer_id"`
	CardNo      string         `gorm:"column:card_no"`
	PolicyNo    *string        `gorm:"column:policy_no"`
	MemberClass *string        `gorm:"column:member_class"`
	HolderName  *string        `gorm:"column:holder_name"`
	Relation    *string        `gorm:"column:relation"`
	ValidFrom   *time.Time     `gorm:"column:valid_from;type:date"`
	ValidTo     *time.Time     `gorm:"column:valid_to;type:date"`
	IsPrimary   bool           `gorm:"column:is_primary"`
	IsActive    bool           `gorm:"column:is_active"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`

	Payer *Payer `gorm:"foreignKey:PayerID"`
}

// TableName memetakan ke tabel patient_insurances.
func (Insurance) TableName() string { return "patient_insurances" }

// Payer memetakan tabel payers (lookup).
type Payer struct {
	ID        int64  `gorm:"primaryKey"`
	Code      string `gorm:"column:code"`
	Name      string `gorm:"column:name"`
	PayerType string `gorm:"column:payer_type"`
	IsActive  bool   `gorm:"column:is_active"`
}

// TableName memetakan ke tabel payers.
func (Payer) TableName() string { return "payers" }

// OCRDocument memetakan tabel patient_ocr_documents.
type OCRDocument struct {
	ID         int64     `gorm:"primaryKey"`
	PatientID  *int64    `gorm:"column:patient_id"`
	DocType    string    `gorm:"column:doc_type"`
	FilePath   string    `gorm:"column:file_path"`
	RawText    *string   `gorm:"column:raw_text"`
	ParsedData *string   `gorm:"column:parsed_data;type:jsonb"`
	Confidence *float64  `gorm:"column:confidence"`
	Status     string    `gorm:"column:status"`
	CreatedBy  *int64    `gorm:"column:created_by"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel patient_ocr_documents.
func (OCRDocument) TableName() string { return "patient_ocr_documents" }

// Wristband memetakan tabel patient_wristbands.
type Wristband struct {
	ID             int64     `gorm:"primaryKey"`
	PatientID      int64     `gorm:"column:patient_id"`
	RegistrationID *int64    `gorm:"column:registration_id"`
	BarcodeValue   string    `gorm:"column:barcode_value"`
	RFIDTag        *string   `gorm:"column:rfid_tag"`
	BandColor      *string   `gorm:"column:band_color"`
	PrintedBy      *int64    `gorm:"column:printed_by"`
	PrintedAt      time.Time `gorm:"column:printed_at"`
	PrintCount     int       `gorm:"column:print_count"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel patient_wristbands.
func (Wristband) TableName() string { return "patient_wristbands" }

// DuplicateCandidate memetakan tabel patient_duplicate_candidates.
type DuplicateCandidate struct {
	ID          int64      `gorm:"primaryKey"`
	PatientAID  int64      `gorm:"column:patient_a_id"`
	PatientBID  int64      `gorm:"column:patient_b_id"`
	Similarity  float64    `gorm:"column:similarity"`
	MatchReason *string    `gorm:"column:match_reason"`
	Status      string     `gorm:"column:status"`
	ReviewedBy  *int64     `gorm:"column:reviewed_by"`
	ReviewedAt  *time.Time `gorm:"column:reviewed_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`

	PatientA *Patient `gorm:"foreignKey:PatientAID"`
	PatientB *Patient `gorm:"foreignKey:PatientBID"`
}

// TableName memetakan ke tabel patient_duplicate_candidates.
func (DuplicateCandidate) TableName() string { return "patient_duplicate_candidates" }

// MergeLog memetakan tabel patient_merge_logs.
type MergeLog struct {
	ID              int64      `gorm:"primaryKey"`
	SourcePatientID int64      `gorm:"column:source_patient_id"`
	TargetPatientID int64      `gorm:"column:target_patient_id"`
	Reason          *string    `gorm:"column:reason"`
	MovedRecords    *string    `gorm:"column:moved_records;type:jsonb"`
	MergedBy        *int64     `gorm:"column:merged_by"`
	MergedAt        time.Time  `gorm:"column:merged_at"`
	IsReverted      bool       `gorm:"column:is_reverted"`
	RevertedAt      *time.Time `gorm:"column:reverted_at"`

	Source *Patient `gorm:"foreignKey:SourcePatientID"`
	Target *Patient `gorm:"foreignKey:TargetPatientID"`
}

// TableName memetakan ke tabel patient_merge_logs.
func (MergeLog) TableName() string { return "patient_merge_logs" }

package laboratory

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// ------------------------------------------------------------ master

// ParameterRow parameter pemeriksaan beserta rujukan yang berlaku untuk pasien (bila diketahui).
type ParameterRow struct {
	ID           int64            `json:"id"`
	TestID       int64            `json:"test_id"`
	Code         string           `json:"code"`
	Name         string           `json:"name"`
	Unit         *string          `json:"unit"`
	ResultType   string           `json:"result_type"`
	Decimals     int16            `json:"decimals"`
	CriticalLow  *decimal.Decimal `json:"critical_low"`
	CriticalHigh *decimal.Decimal `json:"critical_high"`
	SortOrder    int              `json:"sort_order"`
	Options      []string         `json:"options" gorm:"-"`
}

// TestRow pemeriksaan lab.
type TestRow struct {
	ID            int64          `json:"id"`
	Code          string         `json:"code"`
	Name          string         `json:"name"`
	Discipline    string         `json:"discipline"`
	Category      *string        `json:"category"`
	SpecimenType  *string        `json:"specimen_type"`
	ContainerType *string        `json:"container_type"`
	TatMinutes    *int           `json:"tat_minutes"`
	Parameters    []ParameterRow `json:"parameters" gorm:"-"`
}

// ------------------------------------------------------------ order

// OrderRequest order lab dari RME/IGD/ranap.
type OrderRequest struct {
	RegistrationID int64   `json:"registration_id" binding:"required,min=1"`
	TestIDs        []int64 `json:"test_ids" binding:"required,min=1,max=40"`
	Priority       string  `json:"priority" binding:"omitempty,oneof=ROUTINE URGENT CITO"`
	ClinicalInfo   *string `json:"clinical_info" binding:"omitempty,max=1000"`
	Fasting        *bool   `json:"fasting"`
}

// OrderQuery filter worklist lab.
type OrderQuery struct {
	RegistrationID int64
	Status         string
	Date           *time.Time
	Search         string
	Active         bool
}

// OrderRow ringkasan order (worklist).
type OrderRow struct {
	ID              int64     `json:"id"`
	OrderNo         string    `json:"order_no"`
	RegistrationID  int64     `json:"registration_id"`
	RegistrationNo  string    `json:"registration_no"`
	VisitType       string    `json:"visit_type"`
	PatientID       int64     `json:"patient_id"`
	MedicalRecordNo string    `json:"medical_record_no"`
	PatientName     string    `json:"patient_name"`
	Gender          string    `json:"gender"`
	BirthDate       time.Time `json:"birth_date"`
	Location        *string   `json:"location"`
	OrderedByName   *string   `json:"ordered_by_name"`
	Priority        string    `json:"priority"`
	ClinicalInfo    *string   `json:"clinical_info"`
	Fasting         *bool     `json:"fasting"`
	Status          string    `json:"status"`
	OrderedAt       time.Time `json:"ordered_at"`
	TestNames       string    `json:"test_names"`
	CriticalCount   int       `json:"critical_count"`
	TatMinutes      *int      `json:"tat_minutes"`
}

// ResultRow hasil per parameter.
type ResultRow struct {
	ID                 *int64           `json:"id"`
	ParameterID        int64            `json:"parameter_id"`
	ParameterCode      string           `json:"parameter_code"`
	ParameterName      string           `json:"parameter_name"`
	ResultType         string           `json:"result_type"`
	Decimals           int16            `json:"decimals"`
	Options            []string         `json:"options"`
	ResultValue        *string          `json:"result_value"`
	ResultNumeric      *decimal.Decimal `json:"result_numeric"`
	Unit               *string          `json:"unit"`
	ReferenceText      *string          `json:"reference_text"`
	Flag               *string          `json:"flag"`
	IsCritical         bool             `json:"is_critical"`
	CriticalNotifiedAt *time.Time       `json:"critical_notified_at"`
	Status             *string          `json:"status"`
	ValidatedAt        *time.Time       `json:"validated_at"`
	// Hasil sebelumnya (delta check) untuk parameter yang sama.
	PreviousValue *string    `json:"previous_value"`
	PreviousAt    *time.Time `json:"previous_at"`
}

// CultureRow kultur + uji kepekaan.
type CultureRow struct {
	ID             int64         `json:"id"`
	SpecimenSource *string       `json:"specimen_source"`
	GramStain      *string       `json:"gram_stain"`
	Organism       *string       `json:"organism"`
	ColonyCount    *string       `json:"colony_count"`
	GrowthStatus   *string       `json:"growth_status"`
	IsMdro         bool          `json:"is_mdro"`
	ReportedAt     *time.Time    `json:"reported_at"`
	Sensitivities  []Sensitivity `json:"sensitivities"`
}

// PathologyRow laporan PA.
type PathologyRow struct {
	ID              int64      `json:"id"`
	SpecimenSite    *string    `json:"specimen_site"`
	Macroscopic     *string    `json:"macroscopic"`
	Microscopic     *string    `json:"microscopic"`
	Conclusion      *string    `json:"conclusion"`
	PathologistName *string    `json:"pathologist_name"`
	Status          string     `json:"status"`
	SignedAt        *time.Time `json:"signed_at"`
}

// ItemRow item order + hasil.
type ItemRow struct {
	ID         int64         `json:"id"`
	TestID     int64         `json:"test_id"`
	TestCode   string        `json:"test_code"`
	TestName   string        `json:"test_name"`
	Discipline string        `json:"discipline"`
	Kind       string        `json:"kind"` // PARAMETER | KULTUR | PA
	Status     string        `json:"status"`
	Results    []ResultRow   `json:"results"`
	Culture    *CultureRow   `json:"culture"`
	Pathology  *PathologyRow `json:"pathology"`
}

// SpecimenRow spesimen order.
type SpecimenRow struct {
	ID              int64      `json:"id"`
	SpecimenBarcode string     `json:"specimen_barcode"`
	SpecimenType    string     `json:"specimen_type"`
	ContainerType   *string    `json:"container_type"`
	CollectedAt     *time.Time `json:"collected_at"`
	CollectedByName *string    `json:"collected_by_name"`
	ReceivedAt      *time.Time `json:"received_at"`
	ReceivedByName  *string    `json:"received_by_name"`
	RejectionReason *string    `json:"rejection_reason"`
	Status          string     `json:"status"`
}

// OrderDetail order lengkap.
type OrderDetail struct {
	OrderRow
	AgeDays   int           `json:"age_days"`
	Items     []ItemRow     `json:"items"`
	Specimens []SpecimenRow `json:"specimens"`
}

// ResultInput satu nilai hasil.
type ResultInput struct {
	OrderItemID int64  `json:"order_item_id" binding:"required,min=1"`
	ParameterID int64  `json:"parameter_id" binding:"required,min=1"`
	Value       string `json:"value" binding:"max=255"`
}

// ResultsRequest input hasil (batch).
type ResultsRequest struct {
	Results []ResultInput `json:"results" binding:"required,min=1,dive"`
}

// SpecimenReceiveRequest penerimaan spesimen via barcode.
type SpecimenReceiveRequest struct {
	Barcode string `json:"barcode" binding:"required,max=40"`
}

// SpecimenRejectRequest penolakan spesimen.
type SpecimenRejectRequest struct {
	Reason string `json:"reason" binding:"required,max=255"`
}

// CancelRequest pembatalan.
type CancelRequest struct {
	Reason string `json:"reason" binding:"required,max=255"`
}

// SensitivityInput hasil uji kepekaan antibiotik.
type SensitivityInput struct {
	Antibiotic     string           `json:"antibiotic" binding:"required,max=100"`
	MicValue       *string          `json:"mic_value" binding:"omitempty,max=30"`
	ZoneMm         *decimal.Decimal `json:"zone_mm"`
	Interpretation string           `json:"interpretation" binding:"required,oneof=S I R"`
}

// CultureRequest hasil kultur.
type CultureRequest struct {
	SpecimenSource *string            `json:"specimen_source" binding:"omitempty,max=100"`
	GramStain      *string            `json:"gram_stain" binding:"omitempty,max=255"`
	Organism       *string            `json:"organism" binding:"omitempty,max=200"`
	ColonyCount    *string            `json:"colony_count" binding:"omitempty,max=50"`
	GrowthStatus   string             `json:"growth_status" binding:"required,oneof=TUMBUH TIDAK_TUMBUH KONTAMINASI BELUM_FINAL"`
	IsMdro         bool               `json:"is_mdro"`
	Sensitivities  []SensitivityInput `json:"sensitivities" binding:"omitempty,dive"`
}

// PathologyRequest laporan PA.
type PathologyRequest struct {
	SpecimenSite *string `json:"specimen_site" binding:"omitempty,max=150"`
	Macroscopic  *string `json:"macroscopic"`
	Microscopic  *string `json:"microscopic"`
	Conclusion   *string `json:"conclusion"`
}

// ------------------------------------------------------------ bank darah

// PatientLookupRow kunjungan aktif untuk pencarian pasien di laboratorium / bank darah.
type PatientLookupRow struct {
	RegistrationID  int64     `json:"registration_id"`
	RegistrationNo  string    `json:"registration_no"`
	VisitType       string    `json:"visit_type"`
	Status          string    `json:"status"`
	PatientID       int64     `json:"patient_id"`
	MedicalRecordNo string    `json:"medical_record_no"`
	PatientName     string    `json:"patient_name"`
	Gender          string    `json:"gender"`
	BirthDate       time.Time `json:"birth_date"`
	BloodType       *string   `json:"blood_type"`
	Rhesus          *string   `json:"rhesus"`
	Location        *string   `json:"location"`
}

// BagRequest penerimaan kantong darah dari UTD.
type BagRequest struct {
	BagNo           string            `json:"bag_no" binding:"required,max=40"`
	AboGroup        string            `json:"abo_group" binding:"required,oneof=A B AB O"`
	Rhesus          string            `json:"rhesus" binding:"required,oneof=+ -"`
	Component       string            `json:"component" binding:"required,oneof=WB PRC TC FFP LP AHF CRYO WE LEUKO_POOR"`
	VolumeMl        int               `json:"volume_ml" binding:"required,min=10,max=1000"`
	SourceName      string            `json:"source_name" binding:"omitempty,max=100"`
	CollectedDate   string            `json:"collected_date" binding:"required"`
	ExpiryDate      string            `json:"expiry_date" binding:"required"`
	StorageLocation *string           `json:"storage_location" binding:"omitempty,max=60"`
	UnitPrice       *decimal.Decimal  `json:"unit_price"`
	Screening       map[string]string `json:"screening" binding:"required"` // HIV, HBSAG, HCV, SIFILIS, MALARIA -> NR | R
}

// BagRow kantong darah + hasil skrining.
type BagRow struct {
	BloodBag
	Screening    json.RawMessage `json:"screening" gorm:"-"`
	DaysToExpiry int             `json:"days_to_expiry" gorm:"-"`
}

// BagQuery filter stok.
type BagQuery struct {
	Status    string
	AboGroup  string
	Rhesus    string
	Component string
	Search    string
}

// DiscardRequest pemusnahan kantong.
type DiscardRequest struct {
	Status string `json:"status" binding:"required,oneof=KEDALUWARSA DIBUANG"`
	Reason string `json:"reason" binding:"required,max=255"`
}

// StockRow rekap stok per golongan & komponen.
type StockRow struct {
	AboGroup  string `json:"abo_group"`
	Rhesus    string `json:"rhesus"`
	Component string `json:"component"`
	Available int    `json:"available"`
	Reserved  int    `json:"reserved"`
	Expiring  int    `json:"expiring_3d"`
}

// BloodRequestInput permintaan darah.
type BloodRequestInput struct {
	RegistrationID int64            `json:"registration_id" binding:"required,min=1"`
	Component      string           `json:"component" binding:"required,oneof=WB PRC TC FFP LP AHF CRYO WE LEUKO_POOR"`
	QtyBags        int16            `json:"qty_bags" binding:"required,min=1,max=20"`
	Urgency        string           `json:"urgency" binding:"required,oneof=ROUTINE URGENT CITO MTP"`
	Indication     *string          `json:"indication" binding:"omitempty,max=255"`
	HbValue        *decimal.Decimal `json:"hb_value"`
	PatientAbo     *string          `json:"patient_abo" binding:"omitempty,oneof=A B AB O"`
	PatientRhesus  *string          `json:"patient_rhesus" binding:"omitempty,oneof=+ -"`
}

// BloodRequestRow permintaan darah.
type BloodRequestRow struct {
	ID              int64            `json:"id"`
	RequestNo       string           `json:"request_no"`
	RegistrationID  int64            `json:"registration_id"`
	RegistrationNo  string           `json:"registration_no"`
	PatientID       int64            `json:"patient_id"`
	MedicalRecordNo string           `json:"medical_record_no"`
	PatientName     string           `json:"patient_name"`
	Location        *string          `json:"location"`
	RequestedByName *string          `json:"requested_by_name"`
	PatientAbo      *string          `json:"patient_abo"`
	PatientRhesus   *string          `json:"patient_rhesus"`
	Component       string           `json:"component"`
	QtyBags         int16            `json:"qty_bags"`
	Urgency         string           `json:"urgency"`
	Indication      *string          `json:"indication"`
	HbValue         *decimal.Decimal `json:"hb_value"`
	Status          string           `json:"status"`
	RequestedAt     time.Time        `json:"requested_at"`
	CompatibleCount int              `json:"compatible_count"`
	IssuedCount     int              `json:"issued_count"`
}

// CrossmatchRow hasil crossmatch.
type CrossmatchRow struct {
	ID           int64      `json:"id"`
	BloodBagID   int64      `json:"blood_bag_id"`
	BagNo        string     `json:"bag_no"`
	AboGroup     string     `json:"abo_group"`
	Rhesus       string     `json:"rhesus"`
	Component    string     `json:"component"`
	VolumeMl     int        `json:"volume_ml"`
	ExpiryDate   time.Time  `json:"expiry_date"`
	BagStatus    string     `json:"bag_status"`
	MajorResult  string     `json:"major_result"`
	MinorResult  string     `json:"minor_result"`
	AutoControl  *string    `json:"auto_control"`
	TestedByName *string    `json:"tested_by_name"`
	TestedAt     time.Time  `json:"tested_at"`
	ValidUntil   *time.Time `json:"valid_until"`
	IsCompatible bool       `json:"is_compatible"`
}

// TransfusionRow transfusi yang tercatat.
type TransfusionRow struct {
	ID                 int64      `json:"id"`
	BloodBagID         int64      `json:"blood_bag_id"`
	BagNo              string     `json:"bag_no"`
	StartedAt          time.Time  `json:"started_at"`
	EndedAt            *time.Time `json:"ended_at"`
	VolumeGivenMl      *int       `json:"volume_given_ml"`
	Reaction           *string    `json:"reaction"`
	AdministeredByName *string    `json:"administered_by_name"`
	VerifiedByName     *string    `json:"verified_by_name"`
}

// BloodRequestDetail permintaan + crossmatch + transfusi.
type BloodRequestDetail struct {
	BloodRequestRow
	Crossmatches []CrossmatchRow  `json:"crossmatches"`
	Transfusions []TransfusionRow `json:"transfusions"`
}

// CrossmatchInput hasil uji silang satu kantong.
type CrossmatchInput struct {
	BloodBagID  int64   `json:"blood_bag_id" binding:"required,min=1"`
	MajorResult string  `json:"major_result" binding:"required,oneof=COMPATIBLE INCOMPATIBLE"`
	MinorResult string  `json:"minor_result" binding:"required,oneof=COMPATIBLE INCOMPATIBLE"`
	AutoControl *string `json:"auto_control" binding:"omitempty,oneof=NEGATIF POSITIF"`
}

// IssueRequest pengeluaran kantong yang sudah cocok.
type IssueRequest struct {
	BloodBagIDs []int64 `json:"blood_bag_ids" binding:"required,min=1"`
}

// TransfusionRequest pencatatan transfusi di ruangan.
type TransfusionRequest struct {
	BloodBagID    int64   `json:"blood_bag_id" binding:"required,min=1"`
	StartedAt     *string `json:"started_at"`
	EndedAt       *string `json:"ended_at"`
	VolumeGivenMl *int    `json:"volume_given_ml" binding:"omitempty,min=1,max=1000"`
	Reaction      *string `json:"reaction" binding:"omitempty,max=100"`
	VerifiedBy    *int64  `json:"verified_by"`
}

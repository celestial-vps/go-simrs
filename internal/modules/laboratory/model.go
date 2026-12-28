// Package laboratory mengelola Laboratory Information System (LIS) dan Bank Darah RS (BDRS):
// order lab dari RME, pengambilan & penerimaan spesimen berbarcode, input hasil dengan flag otomatis dari
// nilai rujukan (jenis kelamin & umur) serta nilai kritis, validasi, mikrobiologi (kultur + uji kepekaan),
// patologi anatomi, serta stok kantong darah, permintaan darah, crossmatch, pengeluaran, dan transfusi.
package laboratory

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Order memetakan lab_orders.
type Order struct {
	ID             int64          `gorm:"primaryKey"`
	OrderNo        string         `gorm:"column:order_no"`
	RegistrationID int64          `gorm:"column:registration_id"`
	PatientID      int64          `gorm:"column:patient_id"`
	OrderedBy      *int64         `gorm:"column:ordered_by"`
	Priority       string         `gorm:"column:priority"`
	ClinicalInfo   *string        `gorm:"column:clinical_info"`
	Fasting        *bool          `gorm:"column:fasting"`
	Status         string         `gorm:"column:status"`
	OrderedAt      time.Time      `gorm:"column:ordered_at"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Order) TableName() string { return "lab_orders" }

// OrderItem memetakan lab_order_items.
type OrderItem struct {
	ID        int64     `gorm:"primaryKey"`
	OrderID   int64     `gorm:"column:order_id"`
	TestID    int64     `gorm:"column:test_id"`
	Status    string    `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (OrderItem) TableName() string { return "lab_order_items" }

// Specimen memetakan lab_specimens.
type Specimen struct {
	ID              int64      `gorm:"primaryKey"`
	OrderID         int64      `gorm:"column:order_id"`
	SpecimenBarcode string     `gorm:"column:specimen_barcode"`
	SpecimenType    string     `gorm:"column:specimen_type"`
	ContainerType   *string    `gorm:"column:container_type"`
	CollectedAt     *time.Time `gorm:"column:collected_at"`
	CollectedBy     *int64     `gorm:"column:collected_by"`
	ReceivedAt      *time.Time `gorm:"column:received_at"`
	ReceivedBy      *int64     `gorm:"column:received_by"`
	RejectionReason *string    `gorm:"column:rejection_reason"`
	Status          string     `gorm:"column:status"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

func (Specimen) TableName() string { return "lab_specimens" }

// Result memetakan lab_results.
type Result struct {
	ID                 int64            `gorm:"primaryKey"`
	OrderItemID        int64            `gorm:"column:order_item_id"`
	ParameterID        int64            `gorm:"column:parameter_id"`
	SpecimenID         *int64           `gorm:"column:specimen_id"`
	ResultValue        *string          `gorm:"column:result_value"`
	ResultNumeric      *decimal.Decimal `gorm:"column:result_numeric"`
	Unit               *string          `gorm:"column:unit"`
	ReferenceText      *string          `gorm:"column:reference_text"`
	Flag               *string          `gorm:"column:flag"`
	IsCritical         bool             `gorm:"column:is_critical"`
	CriticalNotifiedAt *time.Time       `gorm:"column:critical_notified_at"`
	ResultAt           time.Time        `gorm:"column:result_at"`
	ValidatedBy        *int64           `gorm:"column:validated_by"`
	ValidatedAt        *time.Time       `gorm:"column:validated_at"`
	Status             string           `gorm:"column:status"`
	CreatedAt          time.Time        `gorm:"column:created_at"`
	UpdatedAt          time.Time        `gorm:"column:updated_at"`
}

func (Result) TableName() string { return "lab_results" }

// Pathology memetakan pathology_reports.
type Pathology struct {
	ID            int64      `gorm:"primaryKey"`
	OrderItemID   int64      `gorm:"column:order_item_id"`
	SpecimenSite  *string    `gorm:"column:specimen_site"`
	Macroscopic   *string    `gorm:"column:macroscopic"`
	Microscopic   *string    `gorm:"column:microscopic"`
	Conclusion    *string    `gorm:"column:conclusion"`
	PathologistID *int64     `gorm:"column:pathologist_id"`
	Status        string     `gorm:"column:status"`
	SignedAt      *time.Time `gorm:"column:signed_at"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
}

func (Pathology) TableName() string { return "pathology_reports" }

// Culture memetakan microbiology_cultures.
type Culture struct {
	ID             int64      `gorm:"primaryKey"`
	OrderItemID    int64      `gorm:"column:order_item_id"`
	SpecimenSource *string    `gorm:"column:specimen_source"`
	GramStain      *string    `gorm:"column:gram_stain"`
	Organism       *string    `gorm:"column:organism"`
	ColonyCount    *string    `gorm:"column:colony_count"`
	GrowthStatus   *string    `gorm:"column:growth_status"`
	IsMdro         bool       `gorm:"column:is_mdro"`
	ReportedAt     *time.Time `gorm:"column:reported_at"`
	ValidatedBy    *int64     `gorm:"column:validated_by"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (Culture) TableName() string { return "microbiology_cultures" }

// Sensitivity memetakan microbiology_sensitivities.
type Sensitivity struct {
	ID             int64            `gorm:"primaryKey" json:"id"`
	CultureID      int64            `gorm:"column:culture_id" json:"-"`
	Antibiotic     string           `gorm:"column:antibiotic" json:"antibiotic"`
	MicValue       *string          `gorm:"column:mic_value" json:"mic_value"`
	ZoneMm         *decimal.Decimal `gorm:"column:zone_mm" json:"zone_mm"`
	Interpretation string           `gorm:"column:interpretation" json:"interpretation"`
	CreatedAt      time.Time        `gorm:"column:created_at" json:"-"`
	UpdatedAt      time.Time        `gorm:"column:updated_at" json:"-"`
}

func (Sensitivity) TableName() string { return "microbiology_sensitivities" }

// BloodBag memetakan blood_bags.
type BloodBag struct {
	ID              int64           `gorm:"primaryKey" json:"id"`
	BagNo           string          `gorm:"column:bag_no" json:"bag_no"`
	AboGroup        string          `gorm:"column:abo_group" json:"abo_group"`
	Rhesus          string          `gorm:"column:rhesus" json:"rhesus"`
	Component       string          `gorm:"column:component" json:"component"`
	VolumeMl        int             `gorm:"column:volume_ml" json:"volume_ml"`
	SourceName      string          `gorm:"column:source_name" json:"source_name"`
	CollectedDate   time.Time       `gorm:"column:collected_date" json:"collected_date"`
	ExpiryDate      time.Time       `gorm:"column:expiry_date" json:"expiry_date"`
	ReceivedAt      time.Time       `gorm:"column:received_at" json:"received_at"`
	StorageLocation *string         `gorm:"column:storage_location" json:"storage_location"`
	UnitPrice       decimal.Decimal `gorm:"column:unit_price" json:"unit_price"`
	ScreeningResult *string         `gorm:"column:screening_result;type:jsonb" json:"-"`
	Status          string          `gorm:"column:status" json:"status"`
	CreatedAt       time.Time       `gorm:"column:created_at" json:"-"`
	UpdatedAt       time.Time       `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt       gorm.DeletedAt  `gorm:"column:deleted_at" json:"-"`
}

func (BloodBag) TableName() string { return "blood_bags" }

// BloodRequest memetakan blood_requests.
type BloodRequest struct {
	ID             int64            `gorm:"primaryKey"`
	RequestNo      string           `gorm:"column:request_no"`
	RegistrationID int64            `gorm:"column:registration_id"`
	PatientID      int64            `gorm:"column:patient_id"`
	RequestedBy    *int64           `gorm:"column:requested_by"`
	PatientAbo     *string          `gorm:"column:patient_abo"`
	PatientRhesus  *string          `gorm:"column:patient_rhesus"`
	Component      string           `gorm:"column:component"`
	QtyBags        int16            `gorm:"column:qty_bags"`
	Urgency        string           `gorm:"column:urgency"`
	Indication     *string          `gorm:"column:indication"`
	HbValue        *decimal.Decimal `gorm:"column:hb_value"`
	Status         string           `gorm:"column:status"`
	RequestedAt    time.Time        `gorm:"column:requested_at"`
	CreatedAt      time.Time        `gorm:"column:created_at"`
	UpdatedAt      time.Time        `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt   `gorm:"column:deleted_at"`
}

func (BloodRequest) TableName() string { return "blood_requests" }

// Crossmatch memetakan crossmatch_tests.
type Crossmatch struct {
	ID          int64      `gorm:"primaryKey"`
	RequestID   int64      `gorm:"column:request_id"`
	BloodBagID  int64      `gorm:"column:blood_bag_id"`
	MajorResult string     `gorm:"column:major_result"`
	MinorResult string     `gorm:"column:minor_result"`
	AutoControl *string    `gorm:"column:auto_control"`
	TestedBy    *int64     `gorm:"column:tested_by"`
	TestedAt    time.Time  `gorm:"column:tested_at"`
	ValidUntil  *time.Time `gorm:"column:valid_until"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

func (Crossmatch) TableName() string { return "crossmatch_tests" }

// Transfusion memetakan blood_transfusions.
type Transfusion struct {
	ID             int64      `gorm:"primaryKey"`
	RequestID      *int64     `gorm:"column:request_id"`
	BloodBagID     int64      `gorm:"column:blood_bag_id"`
	RegistrationID int64      `gorm:"column:registration_id"`
	PatientID      int64      `gorm:"column:patient_id"`
	StartedAt      time.Time  `gorm:"column:started_at"`
	EndedAt        *time.Time `gorm:"column:ended_at"`
	VolumeGivenMl  *int       `gorm:"column:volume_given_ml"`
	Reaction       *string    `gorm:"column:reaction"`
	AdministeredBy *int64     `gorm:"column:administered_by"`
	VerifiedBy     *int64     `gorm:"column:verified_by"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (Transfusion) TableName() string { return "blood_transfusions" }

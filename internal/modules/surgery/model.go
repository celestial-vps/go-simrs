// Package surgery mengelola Instalasi Bedah Sentral (IBS): penjadwalan kamar operasi dengan cek bentrok ruang/operator,
// tim operasi, WHO Surgical Safety Checklist (Sign In → Time Out → Sign Out), laporan operasi bertanda tangan elektronik,
// dan pelacakan implan (nomor seri/lot) untuk recall.
package surgery

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Room memetakan operating_rooms.
type Room struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"column:code" json:"code"`
	Name      string    `gorm:"column:name" json:"name"`
	RoomType  string    `gorm:"column:room_type" json:"room_type"`
	UnitID    *int64    `gorm:"column:unit_id" json:"unit_id"`
	IsActive  bool      `gorm:"column:is_active" json:"is_active"`
	CreatedAt time.Time `gorm:"column:created_at" json:"-"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"-"`
}

func (Room) TableName() string { return "operating_rooms" }

// Schedule memetakan or_schedules.
type Schedule struct {
	ID                 int64          `gorm:"primaryKey"`
	ScheduleNo         string         `gorm:"column:schedule_no"`
	RegistrationID     int64          `gorm:"column:registration_id"`
	PatientID          int64          `gorm:"column:patient_id"`
	OperatingRoomID    int64          `gorm:"column:operating_room_id"`
	TariffItemID       *int64         `gorm:"column:tariff_item_id"`
	Icd9cmID           *int64         `gorm:"column:icd9cm_id"`
	ProcedureName      string         `gorm:"column:procedure_name"`
	SurgeryClass       string         `gorm:"column:surgery_class"`
	Urgency            string         `gorm:"column:urgency"`
	PlannedStart       time.Time      `gorm:"column:planned_start"`
	PlannedEnd         time.Time      `gorm:"column:planned_end"`
	ActualStart        *time.Time     `gorm:"column:actual_start"`
	ActualEnd          *time.Time     `gorm:"column:actual_end"`
	OperatorID         *int64         `gorm:"column:operator_id"`
	AnesthesiologistID *int64         `gorm:"column:anesthesiologist_id"`
	PreDiagnosis       *string        `gorm:"column:pre_diagnosis"`
	Status             string         `gorm:"column:status"`
	PostponeReason     *string        `gorm:"column:postpone_reason"`
	CreatedBy          *int64         `gorm:"column:created_by"`
	CreatedAt          time.Time      `gorm:"column:created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Schedule) TableName() string { return "or_schedules" }

// TeamMember memetakan or_team_members.
type TeamMember struct {
	ID           int64     `gorm:"primaryKey"`
	OrScheduleID int64     `gorm:"column:or_schedule_id"`
	EmployeeID   int64     `gorm:"column:employee_id"`
	RoleType     string    `gorm:"column:role_type"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (TeamMember) TableName() string { return "or_team_members" }

// Checklist memetakan surgical_safety_checklists.
type Checklist struct {
	ID           int64      `gorm:"primaryKey"`
	OrScheduleID int64      `gorm:"column:or_schedule_id"`
	Phase        string     `gorm:"column:phase"`
	Items        string     `gorm:"column:items;type:jsonb"`
	IsComplete   bool       `gorm:"column:is_complete"`
	CompletedBy  *int64     `gorm:"column:completed_by"`
	CompletedAt  *time.Time `gorm:"column:completed_at"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at"`
}

func (Checklist) TableName() string { return "surgical_safety_checklists" }

// Report memetakan operation_reports.
type Report struct {
	ID                  int64            `gorm:"primaryKey"`
	OrScheduleID        int64            `gorm:"column:or_schedule_id"`
	PostDiagnosis       *string          `gorm:"column:post_diagnosis"`
	ProcedurePerformed  string           `gorm:"column:procedure_performed"`
	Findings            *string          `gorm:"column:findings"`
	Technique           *string          `gorm:"column:technique"`
	BloodLossMl         *decimal.Decimal `gorm:"column:blood_loss_ml"`
	DurationMinutes     *int             `gorm:"column:duration_minutes"`
	SpecimenSent        bool             `gorm:"column:specimen_sent"`
	SpecimenDescription *string          `gorm:"column:specimen_description"`
	Complications       *string          `gorm:"column:complications"`
	PostOpOrders        *string          `gorm:"column:post_op_orders"`
	Status              string           `gorm:"column:status"`
	SignedBy            *int64           `gorm:"column:signed_by"`
	SignedAt            *time.Time       `gorm:"column:signed_at"`
	SignatureHash       *string          `gorm:"column:signature_hash"`
	CreatedAt           time.Time        `gorm:"column:created_at"`
	UpdatedAt           time.Time        `gorm:"column:updated_at"`
	DeletedAt           gorm.DeletedAt   `gorm:"column:deleted_at"`
}

func (Report) TableName() string { return "operation_reports" }

// Implant memetakan implant_records.
type Implant struct {
	ID            int64           `gorm:"primaryKey"`
	OrScheduleID  int64           `gorm:"column:or_schedule_id"`
	PatientID     int64           `gorm:"column:patient_id"`
	ImplantName   string          `gorm:"column:implant_name"`
	Manufacturer  *string         `gorm:"column:manufacturer"`
	Brand         *string         `gorm:"column:brand"`
	ModelNo       *string         `gorm:"column:model_no"`
	SerialNumber  string          `gorm:"column:serial_number"`
	LotNumber     *string         `gorm:"column:lot_number"`
	SizeSpec      *string         `gorm:"column:size_spec"`
	ExpiryDate    *time.Time      `gorm:"column:expiry_date"`
	BodySite      *string         `gorm:"column:body_site"`
	UnitPrice     decimal.Decimal `gorm:"column:unit_price"`
	VendorID      *int64          `gorm:"column:vendor_id"`
	IsConsignment bool            `gorm:"column:is_consignment"`
	ImplantedAt   time.Time       `gorm:"column:implanted_at"`
	ExplantedAt   *time.Time      `gorm:"column:explanted_at"`
	CreatedAt     time.Time       `gorm:"column:created_at"`
	UpdatedAt     time.Time       `gorm:"column:updated_at"`
	DeletedAt     gorm.DeletedAt  `gorm:"column:deleted_at"`
}

func (Implant) TableName() string { return "implant_records" }

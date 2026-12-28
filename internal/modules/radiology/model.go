// Package radiology mengelola Radiology Information System (RIS): order pemeriksaan dengan nomor aksesi DICOM,
// skrining keselamatan (kontras/kreatinin, kehamilan untuk radiasi pengion), penjadwalan modality worklist,
// pencatatan studi PACS + tautan viewer, serta ekspertise radiolog dengan tanda tangan elektronik dan addendum.
package radiology

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Order memetakan rad_orders.
type Order struct {
	ID              int64            `gorm:"primaryKey"`
	OrderNo         string           `gorm:"column:order_no"`
	AccessionNo     string           `gorm:"column:accession_no"`
	RegistrationID  int64            `gorm:"column:registration_id"`
	PatientID       int64            `gorm:"column:patient_id"`
	ExamID          int64            `gorm:"column:exam_id"`
	OrderedBy       *int64           `gorm:"column:ordered_by"`
	Priority        string           `gorm:"column:priority"`
	ClinicalInfo    *string          `gorm:"column:clinical_info"`
	PregnancyStatus *string          `gorm:"column:pregnancy_status"`
	CreatinineValue *decimal.Decimal `gorm:"column:creatinine_value"`
	ScheduledAt     *time.Time       `gorm:"column:scheduled_at"`
	ModalityAet     *string          `gorm:"column:modality_aet"`
	WorklistSentAt  *time.Time       `gorm:"column:worklist_sent_at"`
	Status          string           `gorm:"column:status"`
	OrderedAt       time.Time        `gorm:"column:ordered_at"`
	CreatedAt       time.Time        `gorm:"column:created_at"`
	UpdatedAt       time.Time        `gorm:"column:updated_at"`
	DeletedAt       gorm.DeletedAt   `gorm:"column:deleted_at"`
}

func (Order) TableName() string { return "rad_orders" }

// Study memetakan rad_studies.
type Study struct {
	ID               int64            `gorm:"primaryKey"`
	OrderID          int64            `gorm:"column:order_id"`
	StudyInstanceUID string           `gorm:"column:study_instance_uid"`
	Modality         *string          `gorm:"column:modality"`
	StudyDate        *time.Time       `gorm:"column:study_date"`
	SeriesCount      int              `gorm:"column:series_count"`
	ImageCount       int              `gorm:"column:image_count"`
	PacsViewerURL    *string          `gorm:"column:pacs_viewer_url"`
	PerformedBy      *int64           `gorm:"column:performed_by"`
	DoseDlpMgycm     *decimal.Decimal `gorm:"column:dose_dlp_mgycm"`
	CreatedAt        time.Time        `gorm:"column:created_at"`
	UpdatedAt        time.Time        `gorm:"column:updated_at"`
}

func (Study) TableName() string { return "rad_studies" }

// Report memetakan rad_reports.
type Report struct {
	ID             int64          `gorm:"primaryKey"`
	OrderID        int64          `gorm:"column:order_id"`
	StudyID        *int64         `gorm:"column:study_id"`
	Findings       *string        `gorm:"column:findings"`
	Impression     *string        `gorm:"column:impression"`
	Recommendation *string        `gorm:"column:recommendation"`
	RadiologistID  *int64         `gorm:"column:radiologist_id"`
	IsCritical     bool           `gorm:"column:is_critical"`
	Status         string         `gorm:"column:status"`
	VerifiedAt     *time.Time     `gorm:"column:verified_at"`
	SignatureHash  *string        `gorm:"column:signature_hash"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Report) TableName() string { return "rad_reports" }

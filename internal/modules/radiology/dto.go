package radiology

import (
	"time"

	"github.com/shopspring/decimal"
)

// ExamRow master pemeriksaan radiologi.
type ExamRow struct {
	ID               int64   `json:"id"`
	Code             string  `json:"code"`
	Name             string  `json:"name"`
	Modality         string  `json:"modality"`
	BodyPart         *string `json:"body_part"`
	ContrastRequired bool    `json:"contrast_required"`
	EstMinutes       int     `json:"est_minutes"`
	IsIonizing       bool    `json:"is_ionizing" gorm:"-"`
}

// OrderRequest order radiologi (satu order per pemeriksaan).
type OrderRequest struct {
	RegistrationID  int64            `json:"registration_id" binding:"required,min=1"`
	ExamIDs         []int64          `json:"exam_ids" binding:"required,min=1,max=10"`
	Priority        string           `json:"priority" binding:"omitempty,oneof=ROUTINE URGENT CITO"`
	ClinicalInfo    string           `json:"clinical_info" binding:"required,max=1000"`
	PregnancyStatus *string          `json:"pregnancy_status" binding:"omitempty,oneof=TIDAK HAMIL TIDAK_TAHU"`
	CreatinineValue *decimal.Decimal `json:"creatinine_value"`
	// Wajib bila pasien hamil dan pemeriksaan memakai radiasi pengion.
	Justification *string `json:"justification" binding:"omitempty,max=500"`
}

// OrderQuery filter worklist radiologi.
type OrderQuery struct {
	RegistrationID int64
	Status         string
	Modality       string
	Date           *time.Time
	Search         string
	Active         bool
}

// OrderRow order radiologi untuk worklist.
type OrderRow struct {
	ID               int64            `json:"id"`
	OrderNo          string           `json:"order_no"`
	AccessionNo      string           `json:"accession_no"`
	RegistrationID   int64            `json:"registration_id"`
	RegistrationNo   string           `json:"registration_no"`
	VisitType        string           `json:"visit_type"`
	PatientID        int64            `json:"patient_id"`
	MedicalRecordNo  string           `json:"medical_record_no"`
	PatientName      string           `json:"patient_name"`
	Gender           string           `json:"gender"`
	BirthDate        time.Time        `json:"birth_date"`
	AllergySummary   *string          `json:"allergy_summary"`
	Location         *string          `json:"location"`
	ExamID           int64            `json:"exam_id"`
	ExamCode         string           `json:"exam_code"`
	ExamName         string           `json:"exam_name"`
	Modality         string           `json:"modality"`
	BodyPart         *string          `json:"body_part"`
	ContrastRequired bool             `json:"contrast_required"`
	OrderedByName    *string          `json:"ordered_by_name"`
	Priority         string           `json:"priority"`
	ClinicalInfo     *string          `json:"clinical_info"`
	PregnancyStatus  *string          `json:"pregnancy_status"`
	CreatinineValue  *decimal.Decimal `json:"creatinine_value"`
	ScheduledAt      *time.Time       `json:"scheduled_at"`
	ModalityAet      *string          `json:"modality_aet"`
	WorklistSentAt   *time.Time       `json:"worklist_sent_at"`
	Status           string           `json:"status"`
	OrderedAt        time.Time        `json:"ordered_at"`
	IsCritical       bool             `json:"is_critical"`
}

// StudyRow studi PACS.
type StudyRow struct {
	ID               int64            `json:"id"`
	StudyInstanceUID string           `json:"study_instance_uid"`
	Modality         *string          `json:"modality"`
	StudyDate        *time.Time       `json:"study_date"`
	SeriesCount      int              `json:"series_count"`
	ImageCount       int              `json:"image_count"`
	PacsViewerURL    *string          `json:"pacs_viewer_url"`
	PerformedByName  *string          `json:"performed_by_name"`
	DoseDlpMgycm     *decimal.Decimal `json:"dose_dlp_mgycm"`
}

// ReportRow ekspertise.
type ReportRow struct {
	ID              int64      `json:"id"`
	Findings        *string    `json:"findings"`
	Impression      *string    `json:"impression"`
	Recommendation  *string    `json:"recommendation"`
	RadiologistName *string    `json:"radiologist_name"`
	IsCritical      bool       `json:"is_critical"`
	Status          string     `json:"status"`
	VerifiedAt      *time.Time `json:"verified_at"`
	SignatureHash   *string    `json:"signature_hash"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// OrderDetail order + studi + ekspertise + riwayat pemeriksaan pasien.
type OrderDetail struct {
	OrderRow
	Study        *StudyRow  `json:"study"`
	Report       *ReportRow `json:"report"`
	PriorStudies []OrderRow `json:"prior_studies"`
	NextActions  []string   `json:"next_actions"`
}

// ScheduleRequest penjadwalan & kirim modality worklist.
type ScheduleRequest struct {
	ScheduledAt string  `json:"scheduled_at" binding:"required"`
	ModalityAet *string `json:"modality_aet" binding:"omitempty,max=16"`
}

// PerformRequest pemeriksaan selesai (studi tersimpan di PACS).
type PerformRequest struct {
	StudyInstanceUID *string          `json:"study_instance_uid" binding:"omitempty,max=128"`
	SeriesCount      int              `json:"series_count" binding:"min=0,max=1000"`
	ImageCount       int              `json:"image_count" binding:"min=0,max=100000"`
	PacsViewerURL    *string          `json:"pacs_viewer_url" binding:"omitempty,max=1000"`
	DoseDlpMgycm     *decimal.Decimal `json:"dose_dlp_mgycm"`
}

// ReportRequest draf ekspertise.
type ReportRequest struct {
	Findings       string  `json:"findings" binding:"required"`
	Impression     string  `json:"impression" binding:"required"`
	Recommendation *string `json:"recommendation"`
	IsCritical     bool    `json:"is_critical"`
}

// AddendumRequest addendum ekspertise FINAL.
type AddendumRequest struct {
	Text string `json:"text" binding:"required,max=4000"`
}

// CancelRequest pembatalan order.
type CancelRequest struct {
	Reason string `json:"reason" binding:"required,max=255"`
}

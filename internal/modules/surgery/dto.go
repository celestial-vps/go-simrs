package surgery

import (
	"time"

	"github.com/shopspring/decimal"
)

// ScheduleQuery filter daftar jadwal operasi.
type ScheduleQuery struct {
	From   time.Time
	To     time.Time
	RoomID int64
	Status string
	Search string
}

// ScheduleRow ringkasan jadwal untuk papan/kalender IBS.
type ScheduleRow struct {
	ID                 int64      `json:"id"`
	ScheduleNo         string     `json:"schedule_no"`
	RegistrationID     int64      `json:"registration_id"`
	RegistrationNo     string     `json:"registration_no"`
	VisitType          string     `json:"visit_type"`
	PatientID          int64      `json:"patient_id"`
	MedicalRecordNo    string     `json:"medical_record_no"`
	PatientName        string     `json:"patient_name"`
	Gender             string     `json:"gender"`
	BirthDate          time.Time  `json:"birth_date"`
	AllergySummary     *string    `json:"allergy_summary"`
	OperatingRoomID    int64      `json:"operating_room_id"`
	RoomCode           string     `json:"room_code"`
	RoomName           string     `json:"room_name"`
	Icd9cmID           *int64     `json:"icd9cm_id"`
	Icd9cmCode         *string    `json:"icd9cm_code"`
	ProcedureName      string     `json:"procedure_name"`
	SurgeryClass       string     `json:"surgery_class"`
	Urgency            string     `json:"urgency"`
	PlannedStart       time.Time  `json:"planned_start"`
	PlannedEnd         time.Time  `json:"planned_end"`
	ActualStart        *time.Time `json:"actual_start"`
	ActualEnd          *time.Time `json:"actual_end"`
	OperatorID         *int64     `json:"operator_id"`
	OperatorName       *string    `json:"operator_name"`
	AnesthesiologistID *int64     `json:"anesthesiologist_id"`
	AnesthesiologistNm *string    `json:"anesthesiologist_name"`
	PreDiagnosis       *string    `json:"pre_diagnosis"`
	Status             string     `json:"status"`
	PostponeReason     *string    `json:"postpone_reason"`
	ChecklistDone      int        `json:"checklist_done"`
	ReportStatus       *string    `json:"report_status"`
	ImplantCount       int        `json:"implant_count"`
}

// TeamInput anggota tim operasi.
type TeamInput struct {
	EmployeeID int64  `json:"employee_id" binding:"required,min=1"`
	RoleType   string `json:"role_type" binding:"required,oneof=OPERATOR ASISTEN_1 ASISTEN_2 ANESTESI PENATA_ANESTESI SCRUB_NURSE SIRKULER PERAWAT_RECOVERY DPJP_ANAK PERFUSIONIS"`
}

// ScheduleRequest membuat/mengubah jadwal operasi.
type ScheduleRequest struct {
	RegistrationID     int64       `json:"registration_id" binding:"required,min=1"`
	OperatingRoomID    int64       `json:"operating_room_id" binding:"required,min=1"`
	Icd9cmID           *int64      `json:"icd9cm_id"`
	ProcedureName      string      `json:"procedure_name" binding:"required,max=255"`
	SurgeryClass       string      `json:"surgery_class" binding:"required,oneof=KECIL SEDANG BESAR KHUSUS"`
	Urgency            string      `json:"urgency" binding:"required,oneof=ELEKTIF URGENT CITO"`
	PlannedStart       string      `json:"planned_start" binding:"required"`
	PlannedEnd         string      `json:"planned_end" binding:"required"`
	OperatorID         int64       `json:"operator_id" binding:"required,min=1"`
	AnesthesiologistID *int64      `json:"anesthesiologist_id"`
	PreDiagnosis       *string     `json:"pre_diagnosis" binding:"omitempty,max=255"`
	Team               []TeamInput `json:"team" binding:"omitempty,dive"`
}

// StatusRequest transisi status jadwal.
type StatusRequest struct {
	Status string  `json:"status" binding:"required,oneof=TERJADWAL PRA_OP BERLANGSUNG RECOVERY SELESAI DITUNDA BATAL"`
	Reason *string `json:"reason" binding:"omitempty,max=255"`
}

// TeamRequest mengganti seluruh anggota tim.
type TeamRequest struct {
	Team []TeamInput `json:"team" binding:"required,dive"`
}

// TeamRow anggota tim dengan nama.
type TeamRow struct {
	ID         int64  `json:"id"`
	EmployeeID int64  `json:"employee_id"`
	FullName   string `json:"full_name"`
	Profession string `json:"profession"`
	RoleType   string `json:"role_type"`
}

// ChecklistItemDef definisi butir WHO SSC.
type ChecklistItemDef struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	AllowNA bool   `json:"allow_na"`
}

// ChecklistPhaseDef definisi satu fase.
type ChecklistPhaseDef struct {
	Phase       string             `json:"phase"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Items       []ChecklistItemDef `json:"items"`
}

// ChecklistItem jawaban satu butir.
type ChecklistItem struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Value string  `json:"value"` // YA | TIDAK | NA | ""
	Note  *string `json:"note,omitempty"`
}

// ChecklistRequest jawaban satu fase; complete=true mengunci fase bila semua butir terpenuhi.
type ChecklistRequest struct {
	Answers  map[string]string `json:"answers" binding:"required"`
	Notes    map[string]string `json:"notes"`
	Complete bool              `json:"complete"`
}

// ChecklistRow fase checklist tersimpan.
type ChecklistRow struct {
	Phase           string          `json:"phase"`
	Items           []ChecklistItem `json:"items"`
	IsComplete      bool            `json:"is_complete"`
	CompletedByName *string         `json:"completed_by_name"`
	CompletedAt     *time.Time      `json:"completed_at"`
}

// ReportRequest isi laporan operasi.
type ReportRequest struct {
	PostDiagnosis       *string          `json:"post_diagnosis" binding:"omitempty,max=255"`
	ProcedurePerformed  string           `json:"procedure_performed" binding:"required"`
	Findings            *string          `json:"findings"`
	Technique           *string          `json:"technique"`
	BloodLossMl         *decimal.Decimal `json:"blood_loss_ml"`
	DurationMinutes     *int             `json:"duration_minutes" binding:"omitempty,min=1,max=2880"`
	SpecimenSent        bool             `json:"specimen_sent"`
	SpecimenDescription *string          `json:"specimen_description" binding:"omitempty,max=255"`
	Complications       *string          `json:"complications"`
	PostOpOrders        *string          `json:"post_op_orders"`
}

// ReportRow laporan operasi.
type ReportRow struct {
	ID                  int64            `json:"id"`
	PostDiagnosis       *string          `json:"post_diagnosis"`
	ProcedurePerformed  string           `json:"procedure_performed"`
	Findings            *string          `json:"findings"`
	Technique           *string          `json:"technique"`
	BloodLossMl         *decimal.Decimal `json:"blood_loss_ml"`
	DurationMinutes     *int             `json:"duration_minutes"`
	SpecimenSent        bool             `json:"specimen_sent"`
	SpecimenDescription *string          `json:"specimen_description"`
	Complications       *string          `json:"complications"`
	PostOpOrders        *string          `json:"post_op_orders"`
	Status              string           `json:"status"`
	SignedByName        *string          `json:"signed_by_name"`
	SignedAt            *time.Time       `json:"signed_at"`
	SignatureHash       *string          `json:"signature_hash"`
	UpdatedAt           time.Time        `json:"updated_at"`
}

// ImplantRequest pencatatan implan.
type ImplantRequest struct {
	ImplantName   string           `json:"implant_name" binding:"required,max=200"`
	Manufacturer  *string          `json:"manufacturer" binding:"omitempty,max=150"`
	Brand         *string          `json:"brand" binding:"omitempty,max=100"`
	ModelNo       *string          `json:"model_no" binding:"omitempty,max=80"`
	SerialNumber  string           `json:"serial_number" binding:"required,max=100"`
	LotNumber     *string          `json:"lot_number" binding:"omitempty,max=80"`
	SizeSpec      *string          `json:"size_spec" binding:"omitempty,max=60"`
	ExpiryDate    *string          `json:"expiry_date"`
	BodySite      *string          `json:"body_site" binding:"omitempty,max=100"`
	UnitPrice     *decimal.Decimal `json:"unit_price"`
	IsConsignment bool             `json:"is_consignment"`
	ImplantedAt   *string          `json:"implanted_at"`
}

// ImplantRow implan untuk pelacakan.
type ImplantRow struct {
	ID              int64           `json:"id"`
	OrScheduleID    int64           `json:"or_schedule_id"`
	ScheduleNo      string          `json:"schedule_no"`
	ProcedureName   string          `json:"procedure_name"`
	PatientID       int64           `json:"patient_id"`
	MedicalRecordNo string          `json:"medical_record_no"`
	PatientName     string          `json:"patient_name"`
	ImplantName     string          `json:"implant_name"`
	Manufacturer    *string         `json:"manufacturer"`
	Brand           *string         `json:"brand"`
	ModelNo         *string         `json:"model_no"`
	SerialNumber    string          `json:"serial_number"`
	LotNumber       *string         `json:"lot_number"`
	SizeSpec        *string         `json:"size_spec"`
	ExpiryDate      *time.Time      `json:"expiry_date"`
	BodySite        *string         `json:"body_site"`
	UnitPrice       decimal.Decimal `json:"unit_price"`
	IsConsignment   bool            `json:"is_consignment"`
	ImplantedAt     time.Time       `json:"implanted_at"`
	ExplantedAt     *time.Time      `json:"explanted_at"`
}

// ScheduleDetail jadwal + tim + checklist + laporan + implan.
type ScheduleDetail struct {
	ScheduleRow
	Team       []TeamRow      `json:"team"`
	Checklists []ChecklistRow `json:"checklists"`
	Report     *ReportRow     `json:"report"`
	Implants   []ImplantRow   `json:"implants"`
	// Transisi status yang diperbolehkan dari status saat ini (untuk tombol UI).
	NextStatuses []string `json:"next_statuses"`
}

// CandidateRow registrasi aktif yang dapat dijadwalkan operasi.
type CandidateRow struct {
	RegistrationID  int64     `json:"registration_id"`
	RegistrationNo  string    `json:"registration_no"`
	VisitType       string    `json:"visit_type"`
	Status          string    `json:"status"`
	PatientID       int64     `json:"patient_id"`
	MedicalRecordNo string    `json:"medical_record_no"`
	PatientName     string    `json:"patient_name"`
	Gender          string    `json:"gender"`
	BirthDate       time.Time `json:"birth_date"`
	Location        *string   `json:"location"`
}

// StaffRow pegawai/dokter untuk tim operasi.
type StaffRow struct {
	EmployeeID     int64   `json:"employee_id"`
	DoctorID       *int64  `json:"doctor_id"`
	FullName       string  `json:"full_name"`
	Profession     string  `json:"profession"`
	Specialization *string `json:"specialization"`
}

// RoomBoard okupansi kamar operasi pada satu hari.
type RoomBoard struct {
	Room
	Schedules []ScheduleRow `json:"schedules"`
	InUse     bool          `json:"in_use"`
}

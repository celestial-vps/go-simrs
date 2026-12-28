package customer_care

import "time"

// IKMElements adalah 9 unsur survei kepuasan (Permenpan RB No. 14/2017).
var IKMElements = []struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}{
	{"U1", "Persyaratan"},
	{"U2", "Sistem, mekanisme, dan prosedur"},
	{"U3", "Waktu penyelesaian"},
	{"U4", "Biaya/tarif"},
	{"U5", "Produk spesifikasi jenis pelayanan"},
	{"U6", "Kompetensi pelaksana"},
	{"U7", "Perilaku pelaksana"},
	{"U8", "Penanganan pengaduan, saran dan masukan"},
	{"U9", "Sarana dan prasarana"},
}

// ComplaintQuery adalah filter daftar pengaduan.
type ComplaintQuery struct {
	Status   string
	Severity string
	Category string
	UnitID   int64
	Overdue  bool
	DateFrom *time.Time
	DateTo   *time.Time
	Search   string
	Page     int
	PerPage  int
}

// ComplaintRequest membuat/memperbarui pengaduan.
type ComplaintRequest struct {
	PatientID       *int64  `json:"patient_id"`
	ReporterName    *string `json:"reporter_name" binding:"omitempty,max=150"`
	ReporterContact *string `json:"reporter_contact" binding:"omitempty,max=60"`
	Channel         string  `json:"channel" binding:"required,oneof=LANGSUNG TELEPON WHATSAPP EMAIL WEB KOTAK_SARAN SOSMED"`
	Category        string  `json:"category" binding:"required,min=3,max=30"`
	UnitID          *int64  `json:"unit_id"`
	Description     string  `json:"description" binding:"required,min=10"`
	Severity        string  `json:"severity" binding:"required,oneof=RENDAH SEDANG TINGGI KRITIS"`
}

// AssignRequest menugaskan pengaduan ke petugas.
type AssignRequest struct {
	UserID int64 `json:"user_id" binding:"required,gt=0"`
}

// ResolveRequest menyelesaikan pengaduan.
type ResolveRequest struct {
	Resolution string `json:"resolution" binding:"required,min=10"`
}

// ComplaintResponse adalah representasi pengaduan.
type ComplaintResponse struct {
	ID              int64      `json:"id"`
	TicketNo        string     `json:"ticket_no"`
	PatientID       *int64     `json:"patient_id"`
	PatientName     *string    `json:"patient_name"`
	MedicalRecordNo *string    `json:"medical_record_no"`
	ReporterName    *string    `json:"reporter_name"`
	ReporterContact *string    `json:"reporter_contact"`
	Channel         string     `json:"channel"`
	Category        string     `json:"category"`
	UnitID          *int64     `json:"unit_id"`
	UnitName        *string    `json:"unit_name"`
	Description     string     `json:"description"`
	Severity        string     `json:"severity"`
	Status          string     `json:"status"`
	AssignedTo      *int64     `json:"assigned_to"`
	AssigneeName    *string    `json:"assignee_name"`
	DueAt           *time.Time `json:"due_at"`
	IsOverdue       bool       `json:"is_overdue"`
	Resolution      *string    `json:"resolution"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	FirstResponseAt *time.Time `json:"first_response_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

// ComplaintSummary adalah ringkasan pengaduan.
type ComplaintSummary struct {
	ByStatus         map[string]int `json:"by_status"`
	BySeverity       map[string]int `json:"by_severity"`
	Overdue          int            `json:"overdue"`
	AvgResolveHours  float64        `json:"avg_resolve_hours"`
	SLACompliancePct float64        `json:"sla_compliance_pct"`
	AvgResponseHours float64        `json:"avg_response_hours"`
}

// SurveyRequest mencatat satu survei IKM.
type SurveyRequest struct {
	PatientID      *int64         `json:"patient_id"`
	RegistrationID *int64         `json:"registration_id"`
	UnitID         *int64         `json:"unit_id"`
	SurveyDate     *string        `json:"survey_date"`
	Answers        map[string]int `json:"answers" binding:"required"`
	Comment        *string        `json:"comment"`
	Channel        string         `json:"channel" binding:"omitempty,oneof=KIOSK WEB WHATSAPP PETUGAS"`
}

// SurveyResponse adalah survei IKM.
type SurveyResponse struct {
	ID             int64          `json:"id"`
	PatientID      *int64         `json:"patient_id"`
	PatientName    *string        `json:"patient_name"`
	RegistrationID *int64         `json:"registration_id"`
	UnitID         *int64         `json:"unit_id"`
	UnitName       *string        `json:"unit_name"`
	SurveyDate     string         `json:"survey_date"`
	Answers        map[string]int `json:"answers"`
	IKMScore       *float64       `json:"ikm_score"`
	Comment        *string        `json:"comment"`
	Channel        string         `json:"channel"`
	CreatedAt      time.Time      `json:"created_at"`
}

// ElementScore adalah nilai rata-rata satu unsur.
type ElementScore struct {
	Code    string  `json:"code"`
	Label   string  `json:"label"`
	NRR     float64 `json:"nrr"`       // nilai rata-rata unsur (1-4)
	Convert float64 `json:"converted"` // NRR x 25
}

// IKMSummary adalah rekap IKM untuk satu periode/unit.
type IKMSummary struct {
	DateFrom    string         `json:"date_from"`
	DateTo      string         `json:"date_to"`
	Respondents int            `json:"respondents"`
	Elements    []ElementScore `json:"elements"`
	IKM         float64        `json:"ikm"`
	Grade       string         `json:"grade"`
	GradeLabel  string         `json:"grade_label"`
}

// ReminderQuery filter pengingat kontrol.
type ReminderQuery struct {
	DateFrom  time.Time
	DateTo    time.Time
	Status    string
	PatientID int64
	Page      int
	PerPage   int
}

// ReminderRequest membuat pengingat kontrol.
type ReminderRequest struct {
	PatientID      int64   `json:"patient_id" binding:"required,gt=0"`
	RegistrationID *int64  `json:"registration_id"`
	PolyclinicID   *int64  `json:"polyclinic_id"`
	DoctorID       *int64  `json:"doctor_id"`
	ControlDate    string  `json:"control_date" binding:"required"`
	RemindAt       *string `json:"remind_at"`
	Channel        string  `json:"channel" binding:"required,oneof=WHATSAPP EMAIL SMS"`
}

// ReminderStatusRequest mengubah status pengingat.
type ReminderStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=DIBATALKAN HADIR TERJADWAL"`
}

// ReminderResponse adalah pengingat kontrol.
type ReminderResponse struct {
	ID              int64      `json:"id"`
	PatientID       int64      `json:"patient_id"`
	PatientName     string     `json:"patient_name"`
	MedicalRecordNo string     `json:"medical_record_no"`
	Phone           *string    `json:"phone"`
	RegistrationID  *int64     `json:"registration_id"`
	PolyclinicID    *int64     `json:"polyclinic_id"`
	PolyclinicName  *string    `json:"polyclinic_name"`
	DoctorID        *int64     `json:"doctor_id"`
	DoctorName      *string    `json:"doctor_name"`
	ControlDate     string     `json:"control_date"`
	RemindAt        time.Time  `json:"remind_at"`
	Channel         string     `json:"channel"`
	Status          string     `json:"status"`
	SentAt          *time.Time `json:"sent_at"`
}

// UserLookup adalah petugas yang dapat ditugaskan.
type UserLookup struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
}

// UnitLookup adalah unit kerja.
type UnitLookup struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

package queue

import "time"

// Tahapan antrean.
const (
	StageAdmisi       = "ADMISI"
	StageNurseStation = "NURSE_STATION"
	StageDoctor       = "DOKTER"
	StagePharmacy     = "FARMASI"
	StageCashier      = "KASIR"
)

// IssueInput adalah parameter penerbitan tiket (dipakai modul lain di dalam transaksi mereka).
type IssueInput struct {
	ClusterID      int64
	ClusterCode    string // dipakai bila ClusterID = 0
	Stage          string
	PolyclinicID   *int64
	DoctorID       *int64
	PatientID      *int64
	BookingID      *int64
	RegistrationID *int64
	Priority       int16
}

// TicketQuery adalah filter daftar tiket.
type TicketQuery struct {
	Date         time.Time
	ClusterID    int64
	Stage        string
	PolyclinicID int64
	Status       string
	Search       string
	Page         int
	PerPage      int
}

// IssueRequest menerbitkan tiket dari kiosk/loket.
type IssueRequest struct {
	ClusterCode  string `json:"cluster_code" binding:"required,max=20"`
	Stage        string `json:"stage" binding:"omitempty,oneof=ADMISI NURSE_STATION DOKTER FARMASI KASIR"`
	PolyclinicID *int64 `json:"polyclinic_id"`
	DoctorID     *int64 `json:"doctor_id"`
	PatientID    *int64 `json:"patient_id"`
	Priority     int16  `json:"priority" binding:"min=0,max=2"`
}

// CallNextRequest memanggil antrean berikutnya untuk sebuah loket.
type CallNextRequest struct {
	CounterID    int64  `json:"counter_id" binding:"required,gt=0"`
	Stage        string `json:"stage" binding:"required,oneof=ADMISI NURSE_STATION DOKTER FARMASI KASIR"`
	PolyclinicID *int64 `json:"polyclinic_id"`
}

// AdvanceRequest menyelesaikan tiket dan menerbitkan tiket tahap berikutnya.
type AdvanceRequest struct {
	NextStage    string `json:"next_stage" binding:"required,oneof=NURSE_STATION DOKTER FARMASI KASIR"`
	PolyclinicID *int64 `json:"polyclinic_id"`
	DoctorID     *int64 `json:"doctor_id"`
}

// CounterRef ringkasan loket.
type CounterRef struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// TicketResponse adalah representasi tiket.
type TicketResponse struct {
	ID              int64      `json:"id"`
	ClusterID       int64      `json:"cluster_id"`
	ClusterCode     string     `json:"cluster_code"`
	ClusterName     string     `json:"cluster_name"`
	QueueDate       string     `json:"queue_date"`
	TicketNo        string     `json:"ticket_no"`
	SequenceNo      int        `json:"sequence_no"`
	Stage           string     `json:"stage"`
	PolyclinicID    *int64     `json:"polyclinic_id"`
	PolyclinicName  *string    `json:"polyclinic_name"`
	DoctorID        *int64     `json:"doctor_id"`
	DoctorName      *string    `json:"doctor_name"`
	CounterID       *int64     `json:"counter_id"`
	CounterName     *string    `json:"counter_name"`
	PatientID       *int64     `json:"patient_id"`
	PatientName     *string    `json:"patient_name"`
	MedicalRecordNo *string    `json:"medical_record_no"`
	BookingID       *int64     `json:"booking_id"`
	RegistrationID  *int64     `json:"registration_id"`
	Priority        int16      `json:"priority"`
	Status          string     `json:"status"`
	CallCount       int        `json:"call_count"`
	IssuedAt        time.Time  `json:"issued_at"`
	CalledAt        *time.Time `json:"called_at"`
	ServedAt        *time.Time `json:"served_at"`
	FinishedAt      *time.Time `json:"finished_at"`
	WaitingMinutes  int        `json:"waiting_minutes"`
	Announcement    string     `json:"announcement"`
}

// BoardResponse adalah data papan display antrean.
type BoardResponse struct {
	Cluster    ClusterResponse  `json:"cluster"`
	Date       string           `json:"date"`
	Calling    []TicketResponse `json:"calling"` // tiket DIPANGGIL/DILAYANI terakhir per loket
	Waiting    []TicketResponse `json:"waiting"`
	Counts     map[string]int   `json:"counts"`
	ServerTime time.Time        `json:"server_time"`
}

// ClusterResponse adalah cluster antrean.
type ClusterResponse struct {
	ID           int64        `json:"id"`
	Code         string       `json:"code"`
	Name         string       `json:"name"`
	Prefix       string       `json:"prefix"`
	DisplayColor *string      `json:"display_color"`
	Counters     []CounterRef `json:"counters"`
}

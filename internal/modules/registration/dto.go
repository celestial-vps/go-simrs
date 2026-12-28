package registration

import (
	"time"

	"github.com/rs-simrs/go-simrs/internal/modules/queue"
)

// Awalan nomor registrasi per jenis kunjungan.
var visitPrefix = map[string]string{
	"RAWAT_JALAN": "RJ", "IGD": "IGD", "RAWAT_INAP": "RI", "PENUNJANG": "PJ", "PONEK": "PNK",
	"HEMODIALISIS": "HD", "KEMOTERAPI": "KMO", "MCU": "MCU",
}

// ListQuery adalah filter daftar registrasi.
type ListQuery struct {
	DateFrom     time.Time
	DateTo       time.Time
	VisitType    string
	PolyclinicID int64
	DoctorID     int64
	PatientID    int64
	PayerID      int64
	Status       string
	ActiveOnly   bool
	Search       string
	Page         int
	PerPage      int
}

// RegistrationRequest mendaftarkan kunjungan. RAWAT_INAP didaftarkan lewat modul ADT (admisi).
type RegistrationRequest struct {
	PatientID     int64   `json:"patient_id" binding:"required,gt=0"`
	VisitType     string  `json:"visit_type" binding:"required,oneof=RAWAT_JALAN IGD PENUNJANG PONEK HEMODIALISIS KEMOTERAPI MCU"`
	BookingID     *int64  `json:"booking_id"`
	ScheduleID    *int64  `json:"schedule_id"`
	PolyclinicID  *int64  `json:"polyclinic_id"`
	DoctorID      *int64  `json:"doctor_id"`
	PayerID       int64   `json:"payer_id" binding:"required,gt=0"`
	MemberClass   *string `json:"member_class" binding:"omitempty,max=10"`
	ReferralType  *string `json:"referral_type" binding:"omitempty,oneof=DATANG_SENDIRI FKTP RS_LAIN POLI_LAIN IGD KONTROL PRB"`
	ReferralNo    *string `json:"referral_no" binding:"omitempty,max=40"`
	ReferralFrom  *string `json:"referral_from" binding:"omitempty,max=150"`
	VisitReason   *string `json:"visit_reason"`
	SEPNo         *string `json:"sep_no" binding:"omitempty,max=30"`
	Priority      int16   `json:"priority" binding:"min=0,max=2"`
	QueueTicketID *int64  `json:"queue_ticket_id"` // tiket ADMISI yang sedang dilayani di loket
}

// UpdateRequest memperbarui data administrasi kunjungan (No. SEP, hak kelas, rujukan).
type UpdateRequest struct {
	SEPNo        *string `json:"sep_no" binding:"omitempty,max=30"`
	MemberClass  *string `json:"member_class" binding:"omitempty,max=10"`
	ReferralType *string `json:"referral_type" binding:"omitempty,oneof=DATANG_SENDIRI FKTP RS_LAIN POLI_LAIN IGD KONTROL PRB"`
	ReferralNo   *string `json:"referral_no" binding:"omitempty,max=40"`
	ReferralFrom *string `json:"referral_from" binding:"omitempty,max=150"`
	VisitReason  *string `json:"visit_reason"`
}

// CancelRequest membatalkan registrasi.
type CancelRequest struct {
	Reason string `json:"reason" binding:"required,min=3,max=255"`
}

// InpatientInput dipakai modul ADT untuk membuat registrasi rawat inap di dalam transaksinya.
type InpatientInput struct {
	PatientID            int64
	ParentRegistrationID *int64
	PayerID              int64
	MemberClass          *string
	DoctorID             *int64
	PolyclinicID         *int64
	ReferralType         *string
	ReferralNo           *string
	ReferralFrom         *string
	VisitReason          *string
	SEPNo                *string
	RegisteredBy         int64
}

// RegistrationResponse adalah representasi kunjungan.
type RegistrationResponse struct {
	ID                   int64      `json:"id"`
	RegistrationNo       string     `json:"registration_no"`
	PatientID            int64      `json:"patient_id"`
	MedicalRecordNo      string     `json:"medical_record_no"`
	PatientName          string     `json:"patient_name"`
	PatientGender        string     `json:"patient_gender"`
	PatientBirthDate     string     `json:"patient_birth_date"`
	VisitType            string     `json:"visit_type"`
	RegistrationAt       time.Time  `json:"registration_at"`
	PolyclinicID         *int64     `json:"polyclinic_id"`
	PolyclinicName       *string    `json:"polyclinic_name"`
	DoctorID             *int64     `json:"doctor_id"`
	DoctorName           *string    `json:"doctor_name"`
	ScheduleID           *int64     `json:"schedule_id"`
	BookingID            *int64     `json:"booking_id"`
	BookingCode          *string    `json:"booking_code"`
	ParentRegistrationID *int64     `json:"parent_registration_id"`
	ParentRegistrationNo *string    `json:"parent_registration_no"`
	PayerID              int64      `json:"payer_id"`
	PayerName            string     `json:"payer_name"`
	PayerType            string     `json:"payer_type"`
	MemberClass          *string    `json:"member_class"`
	IsNewPatient         bool       `json:"is_new_patient"`
	ReferralType         *string    `json:"referral_type"`
	ReferralNo           *string    `json:"referral_no"`
	ReferralFrom         *string    `json:"referral_from"`
	VisitReason          *string    `json:"visit_reason"`
	Status               string     `json:"status"`
	SEPNo                *string    `json:"sep_no"`
	BillStatus           string     `json:"bill_status"`
	ClosedAt             *time.Time `json:"closed_at"`
}

// CreateResponse berisi kunjungan baru dan tiket antrean tahap berikutnya.
type CreateResponse struct {
	Registration RegistrationResponse  `json:"registration"`
	Ticket       *queue.TicketResponse `json:"ticket"`
}

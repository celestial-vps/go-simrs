package booking

import (
	"time"

	"github.com/rs-simrs/go-simrs/internal/modules/queue"
)

// ListQuery adalah filter daftar booking.
type ListQuery struct {
	DateFrom     time.Time
	DateTo       time.Time
	PolyclinicID int64
	DoctorID     int64
	PatientID    int64
	Status       string
	Channel      string
	Search       string
	Page         int
	PerPage      int
}

// BookingRequest membuat booking baru. Pasien lama memakai patient_id; calon pasien baru mengisi data tamu.
type BookingRequest struct {
	PatientID           *int64  `json:"patient_id"`
	GuestName           *string `json:"guest_name" binding:"omitempty,min=2,max=200"`
	GuestNIK            *string `json:"guest_nik" binding:"omitempty,len=16,numeric"`
	GuestPhone          *string `json:"guest_phone" binding:"omitempty,min=8,max=30"`
	ScheduleID          int64   `json:"schedule_id" binding:"required,gt=0"`
	BookingDate         string  `json:"booking_date" binding:"required"`
	Channel             string  `json:"channel" binding:"required,oneof=APM MOBILE_JKN WHATSAPP WEB ONSITE CALL_CENTER MOBILE_APP"`
	PayerID             int64   `json:"payer_id" binding:"required,gt=0"`
	BPJSReferralNo      *string `json:"bpjs_referral_no" binding:"omitempty,max=40"`
	BPJSControlLetterNo *string `json:"bpjs_control_letter_no" binding:"omitempty,max=40"`
}

// CancelRequest membatalkan booking.
type CancelRequest struct {
	Reason string `json:"reason" binding:"required,min=3,max=255"`
}

// CheckInRequest melakukan check-in kedatangan pasien booking.
type CheckInRequest struct {
	IssueTicket *bool `json:"issue_ticket"` // default true: terbitkan tiket antrean pendaftaran
	Priority    int16 `json:"priority" binding:"min=0,max=2"`
}

// BookingResponse adalah representasi booking.
type BookingResponse struct {
	ID                  int64      `json:"id"`
	BookingCode         string     `json:"booking_code"`
	PatientID           *int64     `json:"patient_id"`
	PatientName         *string    `json:"patient_name"`
	MedicalRecordNo     *string    `json:"medical_record_no"`
	GuestName           *string    `json:"guest_name"`
	GuestNIK            *string    `json:"guest_nik"`
	GuestPhone          *string    `json:"guest_phone"`
	DisplayName         string     `json:"display_name"`
	IsNewPatient        bool       `json:"is_new_patient"`
	PolyclinicID        int64      `json:"polyclinic_id"`
	PolyclinicName      string     `json:"polyclinic_name"`
	DoctorID            *int64     `json:"doctor_id"`
	DoctorName          *string    `json:"doctor_name"`
	ScheduleID          *int64     `json:"schedule_id"`
	SessionTime         *string    `json:"session_time"`
	BookingDate         string     `json:"booking_date"`
	EstimatedTime       *string    `json:"estimated_time"`
	QueueNo             *string    `json:"queue_no"`
	Channel             string     `json:"channel"`
	PayerType           string     `json:"payer_type"`
	PayerID             *int64     `json:"payer_id"`
	PayerName           *string    `json:"payer_name"`
	BPJSReferralNo      *string    `json:"bpjs_referral_no"`
	BPJSControlLetterNo *string    `json:"bpjs_control_letter_no"`
	Status              string     `json:"status"`
	CancelReason        *string    `json:"cancel_reason"`
	CheckinAt           *time.Time `json:"checkin_at"`
	CreatedAt           time.Time  `json:"created_at"`
}

// CheckInResponse berisi booking dan tiket antrean pendaftaran (bila diterbitkan).
type CheckInResponse struct {
	Booking BookingResponse       `json:"booking"`
	Ticket  *queue.TicketResponse `json:"ticket"`
}

// NoShowResult hasil penandaan booking tidak hadir.
type NoShowResult struct {
	Marked int64 `json:"marked"`
}

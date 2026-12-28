// Package booking mengelola booking kunjungan rawat jalan omnichannel (APM, Mobile JKN, WhatsApp, web, onsite,
// call center, aplikasi) beserta kuota per penjamin, estimasi jam layanan, check-in, pembatalan, dan tidak hadir.
package booking

import (
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Booking memetakan tabel bookings.
type Booking struct {
	ID                  int64          `gorm:"primaryKey"`
	BookingCode         string         `gorm:"column:booking_code"`
	PatientID           *int64         `gorm:"column:patient_id"`
	GuestName           *string        `gorm:"column:guest_name"`
	GuestNIK            *string        `gorm:"column:guest_nik"`
	GuestPhone          *string        `gorm:"column:guest_phone"`
	PolyclinicID        int64          `gorm:"column:polyclinic_id"`
	DoctorID            *int64         `gorm:"column:doctor_id"`
	ScheduleID          *int64         `gorm:"column:schedule_id"`
	BookingDate         time.Time      `gorm:"column:booking_date;type:date"`
	EstimatedTime       response.Clock `gorm:"column:estimated_time;type:time"`
	QueueNo             *string        `gorm:"column:queue_no"`
	Channel             string         `gorm:"column:channel"`
	PayerType           string         `gorm:"column:payer_type"`
	PayerID             *int64         `gorm:"column:payer_id"`
	BPJSReferralNo      *string        `gorm:"column:bpjs_referral_no"`
	BPJSControlLetterNo *string        `gorm:"column:bpjs_control_letter_no"`
	Status              string         `gorm:"column:status"`
	CancelReason        *string        `gorm:"column:cancel_reason"`
	CheckinAt           *time.Time     `gorm:"column:checkin_at"`
	CreatedAt           time.Time      `gorm:"column:created_at"`
	UpdatedAt           time.Time      `gorm:"column:updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName memetakan ke tabel bookings.
func (Booking) TableName() string { return "bookings" }

// bookingRow adalah booking beserta nama-nama referensi.
type bookingRow struct {
	Booking
	PatientName     *string
	MedicalRecordNo *string
	PolyclinicName  string
	DoctorName      *string
	PayerName       *string
	SessionStart    *response.Clock
	SessionEnd      *response.Clock
}

// patientInfo adalah data pasien yang diperlukan untuk validasi booking.
type patientInfo struct {
	ID              int64
	MedicalRecordNo string
	FullName        string
	BPJSCardNo      *string
	Status          string
	IsDeceased      bool
}

// payerInfo adalah data penjamin.
type payerInfo struct {
	ID        int64
	Name      string
	PayerType string
}

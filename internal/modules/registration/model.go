// Package registration mengelola registrasi kunjungan (rawat jalan, IGD, penunjang, PONEK, hemodialisis, kemoterapi,
// MCU) termasuk validasi penjamin, kuota jadwal untuk pasien datang langsung, tautan booking, dan antrean nurse station.
package registration

import (
	"time"

	"gorm.io/gorm"
)

// Registration memetakan tabel registrations.
type Registration struct {
	ID                   int64          `gorm:"primaryKey"`
	RegistrationNo       string         `gorm:"column:registration_no"`
	PatientID            int64          `gorm:"column:patient_id"`
	VisitType            string         `gorm:"column:visit_type"`
	RegistrationAt       time.Time      `gorm:"column:registration_at"`
	PolyclinicID         *int64         `gorm:"column:polyclinic_id"`
	DoctorID             *int64         `gorm:"column:doctor_id"`
	ScheduleID           *int64         `gorm:"column:schedule_id"`
	BookingID            *int64         `gorm:"column:booking_id"`
	ParentRegistrationID *int64         `gorm:"column:parent_registration_id"`
	PayerID              int64          `gorm:"column:payer_id"`
	PayerType            string         `gorm:"column:payer_type"`
	MemberClass          *string        `gorm:"column:member_class"`
	IsNewPatient         bool           `gorm:"column:is_new_patient"`
	ReferralType         *string        `gorm:"column:referral_type"`
	ReferralNo           *string        `gorm:"column:referral_no"`
	ReferralFrom         *string        `gorm:"column:referral_from"`
	VisitReason          *string        `gorm:"column:visit_reason"`
	Status               string         `gorm:"column:status"`
	SEPNo                *string        `gorm:"column:sep_no"`
	BillStatus           string         `gorm:"column:bill_status"`
	ClosedAt             *time.Time     `gorm:"column:closed_at"`
	RegisteredBy         *int64         `gorm:"column:registered_by"`
	CreatedAt            time.Time      `gorm:"column:created_at"`
	UpdatedAt            time.Time      `gorm:"column:updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName memetakan ke tabel registrations.
func (Registration) TableName() string { return "registrations" }

// bookingRef adalah data booking yang dipakai saat registrasi.
type bookingRef struct {
	ID                  int64
	PatientID           *int64
	PolyclinicID        int64
	DoctorID            *int64
	ScheduleID          *int64
	BookingDate         time.Time
	PayerID             *int64
	PayerType           string
	Status              string
	BPJSReferralNo      *string
	BPJSControlLetterNo *string
}

// patientRef adalah data pasien untuk validasi registrasi.
type patientRef struct {
	ID              int64
	MedicalRecordNo string
	FullName        string
	BPJSCardNo      *string
	Status          string
	IsDeceased      bool
	BirthDate       time.Time
}

// payerRef adalah data penjamin.
type payerRef struct {
	ID        int64
	Name      string
	PayerType string
}

// registrationRow adalah registrasi beserta nama-nama referensi.
type registrationRow struct {
	Registration
	MedicalRecordNo string
	PatientName     string
	PatientGender   string
	PatientBirth    time.Time
	PolyclinicName  *string
	DoctorName      *string
	PayerName       string
	BookingCode     *string
	ParentNo        *string
}

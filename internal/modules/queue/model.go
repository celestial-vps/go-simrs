// Package queue mengelola antrean multi-cluster (Poli Reguler, Subspesialis, Eksekutif, Farmasi, Kasir) dengan tahapan
// ADMISI -> NURSE_STATION -> DOKTER -> FARMASI -> KASIR, pemanggilan berprioritas, dan papan display.
package queue

import (
	"time"
)

// Cluster memetakan tabel queue_clusters.
type Cluster struct {
	ID           int64     `gorm:"primaryKey"`
	Code         string    `gorm:"column:code"`
	Name         string    `gorm:"column:name"`
	Prefix       string    `gorm:"column:prefix"`
	DisplayColor *string   `gorm:"column:display_color"`
	IsActive     bool      `gorm:"column:is_active"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel queue_clusters.
func (Cluster) TableName() string { return "queue_clusters" }

// Counter memetakan tabel queue_counters (loket).
type Counter struct {
	ID           int64     `gorm:"primaryKey"`
	ClusterID    int64     `gorm:"column:cluster_id"`
	Code         string    `gorm:"column:code"`
	Name         string    `gorm:"column:name"`
	PolyclinicID *int64    `gorm:"column:polyclinic_id"`
	IsActive     bool      `gorm:"column:is_active"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel queue_counters.
func (Counter) TableName() string { return "queue_counters" }

// Ticket memetakan tabel queue_tickets.
type Ticket struct {
	ID             int64      `gorm:"primaryKey"`
	ClusterID      int64      `gorm:"column:cluster_id"`
	QueueDate      time.Time  `gorm:"column:queue_date;type:date"`
	TicketNo       string     `gorm:"column:ticket_no"`
	SequenceNo     int        `gorm:"column:sequence_no"`
	Stage          string     `gorm:"column:stage"`
	PolyclinicID   *int64     `gorm:"column:polyclinic_id"`
	DoctorID       *int64     `gorm:"column:doctor_id"`
	CounterID      *int64     `gorm:"column:counter_id"`
	PatientID      *int64     `gorm:"column:patient_id"`
	BookingID      *int64     `gorm:"column:booking_id"`
	RegistrationID *int64     `gorm:"column:registration_id"`
	Priority       int16      `gorm:"column:priority"`
	Status         string     `gorm:"column:status"`
	CallCount      int        `gorm:"column:call_count"`
	IssuedAt       time.Time  `gorm:"column:issued_at"`
	CalledAt       *time.Time `gorm:"column:called_at"`
	ServedAt       *time.Time `gorm:"column:served_at"`
	FinishedAt     *time.Time `gorm:"column:finished_at"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel queue_tickets.
func (Ticket) TableName() string { return "queue_tickets" }

// ticketRow adalah tiket beserta nama-nama referensi (hasil join).
type ticketRow struct {
	Ticket
	ClusterCode     string
	ClusterName     string
	CounterName     *string
	PolyclinicName  *string
	DoctorName      *string
	PatientName     *string
	MedicalRecordNo *string
}

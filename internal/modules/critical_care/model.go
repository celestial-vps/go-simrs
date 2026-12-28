// Package critical_care mengelola perawatan intensif ICU/ICCU/NICU/PICU/HCU: flowsheet tanda vital per jam,
// balans cairan otomatis (intake - output), catatan ventilator & AGD, serta skor klinis (GCS, SOFA, NEWS2, dll.).
package critical_care

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Flowsheet memetakan icu_flowsheets (satu baris per pasien per jam).
type Flowsheet struct {
	ID              int64            `gorm:"primaryKey"`
	RegistrationID  int64            `gorm:"column:registration_id"`
	AdmissionID     *int64           `gorm:"column:admission_id"`
	PatientID       int64            `gorm:"column:patient_id"`
	RecordedAt      time.Time        `gorm:"column:recorded_at"`
	HeartRate       *int16           `gorm:"column:heart_rate"`
	Systolic        *int16           `gorm:"column:systolic"`
	Diastolic       *int16           `gorm:"column:diastolic"`
	MapMmhg         *int16           `gorm:"column:map_mmhg"`
	RespiratoryRate *int16           `gorm:"column:respiratory_rate"`
	SpO2            *int16           `gorm:"column:spo2"`
	TemperatureC    *decimal.Decimal `gorm:"column:temperature_c"`
	CvpCmh2o        *decimal.Decimal `gorm:"column:cvp_cmh2o"`
	GCSTotal        *int16           `gorm:"column:gcs_total"`
	RassScore       *int16           `gorm:"column:rass_score"`
	PainScore       *int16           `gorm:"column:pain_score"`
	Inotropes       *string          `gorm:"column:inotropes;type:jsonb"`
	Infusions       *string          `gorm:"column:infusions;type:jsonb"`
	NursingNotes    *string          `gorm:"column:nursing_notes"`
	RecordedBy      *int64           `gorm:"column:recorded_by"`
	CreatedAt       time.Time        `gorm:"column:created_at"`
	UpdatedAt       time.Time        `gorm:"column:updated_at"`
	DeletedAt       gorm.DeletedAt   `gorm:"column:deleted_at"`
}

func (Flowsheet) TableName() string { return "icu_flowsheets" }

// Fluid memetakan fluid_balance_entries.
type Fluid struct {
	ID             int64           `gorm:"primaryKey"`
	RegistrationID int64           `gorm:"column:registration_id"`
	PatientID      int64           `gorm:"column:patient_id"`
	RecordedAt     time.Time       `gorm:"column:recorded_at"`
	Direction      string          `gorm:"column:direction"`
	FluidType      string          `gorm:"column:fluid_type"`
	Description    *string         `gorm:"column:description"`
	VolumeMl       decimal.Decimal `gorm:"column:volume_ml"`
	RecordedBy     *int64          `gorm:"column:recorded_by"`
	CreatedAt      time.Time       `gorm:"column:created_at"`
	UpdatedAt      time.Time       `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"column:deleted_at"`
}

func (Fluid) TableName() string { return "fluid_balance_entries" }

// Ventilator memetakan ventilator_records.
type Ventilator struct {
	ID              int64            `gorm:"primaryKey" json:"id"`
	RegistrationID  int64            `gorm:"column:registration_id" json:"registration_id"`
	PatientID       int64            `gorm:"column:patient_id" json:"patient_id"`
	RecordedAt      time.Time        `gorm:"column:recorded_at" json:"recorded_at"`
	Mode            string           `gorm:"column:mode" json:"mode"`
	Fio2Pct         *int16           `gorm:"column:fio2_pct" json:"fio2_pct"`
	PeepCmh2o       *decimal.Decimal `gorm:"column:peep_cmh2o" json:"peep_cmh2o"`
	TidalVolumeMl   *int16           `gorm:"column:tidal_volume_ml" json:"tidal_volume_ml"`
	RrSet           *int16           `gorm:"column:rr_set" json:"rr_set"`
	RrTotal         *int16           `gorm:"column:rr_total" json:"rr_total"`
	PressureSupport *decimal.Decimal `gorm:"column:pressure_support" json:"pressure_support"`
	PeakPressure    *decimal.Decimal `gorm:"column:peak_pressure" json:"peak_pressure"`
	PlateauPressure *decimal.Decimal `gorm:"column:plateau_pressure" json:"plateau_pressure"`
	MinuteVolume    *decimal.Decimal `gorm:"column:minute_volume" json:"minute_volume"`
	EttSize         *string          `gorm:"column:ett_size" json:"ett_size"`
	EttDepthCm      *decimal.Decimal `gorm:"column:ett_depth_cm" json:"ett_depth_cm"`
	CuffPressure    *decimal.Decimal `gorm:"column:cuff_pressure" json:"cuff_pressure"`
	AbgPh           *decimal.Decimal `gorm:"column:abg_ph" json:"abg_ph"`
	AbgPco2         *decimal.Decimal `gorm:"column:abg_pco2" json:"abg_pco2"`
	AbgPo2          *decimal.Decimal `gorm:"column:abg_po2" json:"abg_po2"`
	AbgHco3         *decimal.Decimal `gorm:"column:abg_hco3" json:"abg_hco3"`
	AbgBe           *decimal.Decimal `gorm:"column:abg_be" json:"abg_be"`
	VentDay         *int             `gorm:"column:vent_day" json:"vent_day"`
	RecordedBy      *int64           `gorm:"column:recorded_by" json:"recorded_by"`
	CreatedAt       time.Time        `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time        `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt       gorm.DeletedAt   `gorm:"column:deleted_at" json:"-"`
}

func (Ventilator) TableName() string { return "ventilator_records" }

// Score memetakan clinical_scores.
type Score struct {
	ID             int64           `gorm:"primaryKey"`
	RegistrationID int64           `gorm:"column:registration_id"`
	PatientID      int64           `gorm:"column:patient_id"`
	ScoreType      string          `gorm:"column:score_type"`
	TotalScore     decimal.Decimal `gorm:"column:total_score"`
	Components     *string         `gorm:"column:components;type:jsonb"`
	Interpretation *string         `gorm:"column:interpretation"`
	ScoredAt       time.Time       `gorm:"column:scored_at"`
	ScoredBy       *int64          `gorm:"column:scored_by"`
	CreatedAt      time.Time       `gorm:"column:created_at"`
	UpdatedAt      time.Time       `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"column:deleted_at"`
}

func (Score) TableName() string { return "clinical_scores" }

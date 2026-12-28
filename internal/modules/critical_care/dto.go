package critical_care

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// PatientRow pasien di ruang perawatan intensif.
type PatientRow struct {
	RegistrationID   int64            `json:"registration_id"`
	AdmissionID      int64            `json:"admission_id"`
	AdmissionNo      string           `json:"admission_no"`
	PatientID        int64            `json:"patient_id"`
	MedicalRecordNo  string           `json:"medical_record_no"`
	PatientName      string           `json:"patient_name"`
	Gender           string           `json:"gender"`
	BirthDate        time.Time        `json:"birth_date"`
	WardID           int64            `json:"ward_id"`
	WardName         string           `json:"ward_name"`
	WardClass        string           `json:"ward_class"`
	BedCode          string           `json:"bed_code"`
	DPJPName         *string          `json:"dpjp_name"`
	AdmittedAt       time.Time        `json:"admitted_at"`
	DiagnosisOnAdmit *string          `json:"diagnosis_on_admit"`
	OnVentilator     bool             `json:"on_ventilator"`
	LastRecordedAt   *time.Time       `json:"last_recorded_at"`
	BalanceTodayMl   *decimal.Decimal `json:"balance_today_ml"`
	WeightKg         *decimal.Decimal `json:"weight_kg"`
	LastNews2        *decimal.Decimal `json:"last_news2"`
	LastSofa         *decimal.Decimal `json:"last_sofa"`
	PayerName        string           `json:"payer_name"`
}

// FlowsheetRequest input flowsheet per jam (recorded_at dibulatkan ke jam).
type FlowsheetRequest struct {
	RecordedAt      *string          `json:"recorded_at"`
	HeartRate       *int16           `json:"heart_rate" binding:"omitempty,min=0,max=300"`
	Systolic        *int16           `json:"systolic" binding:"omitempty,min=0,max=300"`
	Diastolic       *int16           `json:"diastolic" binding:"omitempty,min=0,max=200"`
	RespiratoryRate *int16           `json:"respiratory_rate" binding:"omitempty,min=0,max=80"`
	SpO2            *int16           `json:"spo2" binding:"omitempty,min=0,max=100"`
	TemperatureC    *decimal.Decimal `json:"temperature_c"`
	CvpCmh2o        *decimal.Decimal `json:"cvp_cmh2o"`
	GCSTotal        *int16           `json:"gcs_total" binding:"omitempty,min=3,max=15"`
	RassScore       *int16           `json:"rass_score" binding:"omitempty,min=-5,max=4"`
	PainScore       *int16           `json:"pain_score" binding:"omitempty,min=0,max=10"`
	Inotropes       json.RawMessage  `json:"inotropes"`
	Infusions       json.RawMessage  `json:"infusions"`
	NursingNotes    *string          `json:"nursing_notes"`
}

// FlowsheetRow flowsheet tersimpan.
type FlowsheetRow struct {
	ID              int64            `json:"id"`
	RecordedAt      time.Time        `json:"recorded_at"`
	HeartRate       *int16           `json:"heart_rate"`
	Systolic        *int16           `json:"systolic"`
	Diastolic       *int16           `json:"diastolic"`
	MapMmhg         *int16           `json:"map_mmhg"`
	RespiratoryRate *int16           `json:"respiratory_rate"`
	SpO2            *int16           `json:"spo2"`
	TemperatureC    *decimal.Decimal `json:"temperature_c"`
	CvpCmh2o        *decimal.Decimal `json:"cvp_cmh2o"`
	GCSTotal        *int16           `json:"gcs_total"`
	RassScore       *int16           `json:"rass_score"`
	PainScore       *int16           `json:"pain_score"`
	Inotropes       json.RawMessage  `json:"inotropes"`
	Infusions       json.RawMessage  `json:"infusions"`
	NursingNotes    *string          `json:"nursing_notes"`
	RecordedByName  *string          `json:"recorded_by_name"`
}

// FluidRequest input intake/output cairan.
type FluidRequest struct {
	RecordedAt  *string         `json:"recorded_at"`
	Direction   string          `json:"direction" binding:"required,oneof=INTAKE OUTPUT"`
	FluidType   string          `json:"fluid_type" binding:"required,oneof=INFUS OBAT_IV ORAL NGT TRANSFUSI URINE DRAIN MUNTAH BAB IWL NGT_RESIDU PERDARAHAN"`
	Description *string         `json:"description" binding:"omitempty,max=150"`
	VolumeMl    decimal.Decimal `json:"volume_ml" binding:"required"`
}

// FluidRow entri cairan.
type FluidRow struct {
	ID          int64           `json:"id"`
	RecordedAt  time.Time       `json:"recorded_at"`
	Direction   string          `json:"direction"`
	FluidType   string          `json:"fluid_type"`
	Description *string         `json:"description"`
	VolumeMl    decimal.Decimal `json:"volume_ml"`
	RecordedBy  *string         `json:"recorded_by"`
}

// FluidDay rekap balans harian (view v_fluid_balance_daily).
type FluidDay struct {
	BalanceDate time.Time       `json:"balance_date"`
	IntakeMl    decimal.Decimal `json:"intake_ml"`
	OutputMl    decimal.Decimal `json:"output_ml"`
	BalanceMl   decimal.Decimal `json:"balance_ml"`
}

// FluidSummary daftar entri + rekap per hari + kumulatif.
type FluidSummary struct {
	Entries    []FluidRow      `json:"entries"`
	Daily      []FluidDay      `json:"daily"`
	Cumulative decimal.Decimal `json:"cumulative_ml"`
	// Urine output 6 jam terakhir (mL/kg/jam) untuk deteksi oliguria.
	UrineRate6h *decimal.Decimal `json:"urine_ml_kg_h_6h"`
}

// VentilatorRequest setting & AGD ventilator.
type VentilatorRequest struct {
	RecordedAt      *string          `json:"recorded_at"`
	Mode            string           `json:"mode" binding:"required,max=20"`
	Fio2Pct         *int16           `json:"fio2_pct" binding:"omitempty,min=21,max=100"`
	PeepCmh2o       *decimal.Decimal `json:"peep_cmh2o"`
	TidalVolumeMl   *int16           `json:"tidal_volume_ml" binding:"omitempty,min=0,max=2000"`
	RrSet           *int16           `json:"rr_set"`
	RrTotal         *int16           `json:"rr_total"`
	PressureSupport *decimal.Decimal `json:"pressure_support"`
	PeakPressure    *decimal.Decimal `json:"peak_pressure"`
	PlateauPressure *decimal.Decimal `json:"plateau_pressure"`
	MinuteVolume    *decimal.Decimal `json:"minute_volume"`
	EttSize         *string          `json:"ett_size" binding:"omitempty,max=10"`
	EttDepthCm      *decimal.Decimal `json:"ett_depth_cm"`
	CuffPressure    *decimal.Decimal `json:"cuff_pressure"`
	AbgPh           *decimal.Decimal `json:"abg_ph"`
	AbgPco2         *decimal.Decimal `json:"abg_pco2"`
	AbgPo2          *decimal.Decimal `json:"abg_po2"`
	AbgHco3         *decimal.Decimal `json:"abg_hco3"`
	AbgBe           *decimal.Decimal `json:"abg_be"`
}

// VentilatorRow catatan ventilator + rasio P/F.
type VentilatorRow struct {
	Ventilator
	RecordedByName *string          `json:"recorded_by_name" gorm:"column:recorded_by_name"`
	PFRatio        *decimal.Decimal `json:"pf_ratio" gorm:"-"`
	Alerts         []string         `json:"alerts" gorm:"-"`
}

// WardRow ruang intensif beserta okupansi.
type WardRow struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	WardClass string `json:"ward_class"`
	TotalBeds int    `json:"total_beds"`
	Occupied  int    `json:"occupied"`
}

// FlowsheetQuery rentang waktu flowsheet.
type FlowsheetQuery struct {
	From time.Time
	To   time.Time
}

// ScoreRequest skor klinis; total dihitung server dari komponen.
type ScoreRequest struct {
	ScoreType  string         `json:"score_type" binding:"required,oneof=GCS APACHE_II SOFA NEWS2 MEWS PEWS BRADEN MORSE_FALL HUMPTY_DUMPTY BARTHEL NRS APGAR CURB65 ALDRETE RASS CAM_ICU NUTRISCORE"`
	Components map[string]int `json:"components" binding:"required"`
	ScoredAt   *string        `json:"scored_at"`
}

// ScoreRow skor tersimpan.
type ScoreRow struct {
	ID             int64           `json:"id"`
	ScoreType      string          `json:"score_type"`
	TotalScore     decimal.Decimal `json:"total_score"`
	Components     json.RawMessage `json:"components"`
	Interpretation *string         `json:"interpretation"`
	ScoredAt       time.Time       `json:"scored_at"`
	ScoredBy       *string         `json:"scored_by"`
}

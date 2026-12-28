// Package doctor_salary mengelola konfigurasi skema gaji dokter (Tetap vs Mitra/Tamu), aturan pembagian
// jasa medis, serta indeks poin remunerasi tenaga non-dokter (perawat, apoteker, nakes, manajemen).
package doctor_salary

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// DoctorSalaryConfig memetakan tabel doctor_salary_configs.
type DoctorSalaryConfig struct {
	ID                      int64           `gorm:"primaryKey"`
	EmployeeID              int64           `gorm:"column:employee_id"`
	SchemeType              string          `gorm:"column:scheme_type"`
	BaseSalary              decimal.Decimal `gorm:"column:base_salary"`
	FunctionalAllowance     decimal.Decimal `gorm:"column:functional_allowance"`
	DutyPayPerShift         decimal.Decimal `gorm:"column:duty_pay_per_shift"`
	OncallPayPerShift       decimal.Decimal `gorm:"column:oncall_pay_per_shift"`
	MedicalFeeEnabled       bool            `gorm:"column:medical_fee_enabled"`
	FeeForServicePct        decimal.Decimal `gorm:"column:fee_for_service_pct"`
	MinimumGuarantee        decimal.Decimal `gorm:"column:minimum_guarantee"`
	MinimumGuaranteeEnabled bool            `gorm:"column:minimum_guarantee_enabled"`
	TaxMethod               string          `gorm:"column:tax_method"`
	EffectiveFrom           time.Time       `gorm:"column:effective_from;type:date"`
	EffectiveTo             *time.Time      `gorm:"column:effective_to;type:date"`
	IsActive                bool            `gorm:"column:is_active"`
	CreatedAt               time.Time       `gorm:"column:created_at"`
	UpdatedAt               time.Time       `gorm:"column:updated_at"`
	DeletedAt               gorm.DeletedAt  `gorm:"column:deleted_at;index"`

	Employee *Employee `gorm:"foreignKey:EmployeeID"`
}

// TableName memetakan ke tabel doctor_salary_configs.
func (DoctorSalaryConfig) TableName() string { return "doctor_salary_configs" }

// DoctorFeeRule memetakan tabel doctor_fee_rules.
type DoctorFeeRule struct {
	ID             int64            `gorm:"primaryKey"`
	EmployeeID     *int64           `gorm:"column:employee_id"`
	PolyclinicID   *int64           `gorm:"column:polyclinic_id"`
	RoleType       string           `gorm:"column:role_type"`
	ServiceGroup   string           `gorm:"column:service_group"`
	PayerType      string           `gorm:"column:payer_type"`
	SharePct       decimal.Decimal  `gorm:"column:share_pct"`
	FixedAmount    *decimal.Decimal `gorm:"column:fixed_amount"`
	ReleaseTrigger string           `gorm:"column:release_trigger"`
	EffectiveFrom  time.Time        `gorm:"column:effective_from;type:date"`
	EffectiveTo    *time.Time       `gorm:"column:effective_to;type:date"`
	IsActive       bool             `gorm:"column:is_active"`
	CreatedAt      time.Time        `gorm:"column:created_at"`
	UpdatedAt      time.Time        `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt   `gorm:"column:deleted_at;index"`

	Employee   *Employee   `gorm:"foreignKey:EmployeeID"`
	Polyclinic *Polyclinic `gorm:"foreignKey:PolyclinicID"`
}

// TableName memetakan ke tabel doctor_fee_rules.
func (DoctorFeeRule) TableName() string { return "doctor_fee_rules" }

// RemunIndex memetakan tabel remun_indices.
type RemunIndex struct {
	ID        int64           `gorm:"primaryKey"`
	Category  string          `gorm:"column:category"`
	Code      string          `gorm:"column:code"`
	Name      string          `gorm:"column:name"`
	Points    decimal.Decimal `gorm:"column:points"`
	IsActive  bool            `gorm:"column:is_active"`
	CreatedAt time.Time       `gorm:"column:created_at"`
	UpdatedAt time.Time       `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel remun_indices.
func (RemunIndex) TableName() string { return "remun_indices" }

// EmployeeRemunIndex memetakan tabel employee_remun_indices.
type EmployeeRemunIndex struct {
	ID            int64      `gorm:"primaryKey"`
	EmployeeID    int64      `gorm:"column:employee_id"`
	RemunIndexID  int64      `gorm:"column:remun_index_id"`
	EffectiveFrom time.Time  `gorm:"column:effective_from;type:date"`
	EffectiveTo   *time.Time `gorm:"column:effective_to;type:date"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`

	Index *RemunIndex `gorm:"foreignKey:RemunIndexID"`
}

// TableName memetakan ke tabel employee_remun_indices.
func (EmployeeRemunIndex) TableName() string { return "employee_remun_indices" }

// RemunKPIScore memetakan tabel remun_kpi_scores.
type RemunKPIScore struct {
	ID          int64           `gorm:"primaryKey"`
	EmployeeID  int64           `gorm:"column:employee_id"`
	PeriodYear  int16           `gorm:"column:period_year"`
	PeriodMonth int16           `gorm:"column:period_month"`
	KPIScore    decimal.Decimal `gorm:"column:kpi_score"`
	Notes       *string         `gorm:"column:notes"`
	ScoredBy    *int64          `gorm:"column:scored_by"`
	CreatedAt   time.Time       `gorm:"column:created_at"`
	UpdatedAt   time.Time       `gorm:"column:updated_at"`
}

// TableName memetakan ke tabel remun_kpi_scores.
func (RemunKPIScore) TableName() string { return "remun_kpi_scores" }

// Employee (ringkas).
type Employee struct {
	ID           int64          `gorm:"primaryKey"`
	EmployeeNo   string         `gorm:"column:employee_no"`
	FullName     string         `gorm:"column:full_name"`
	FrontTitle   *string        `gorm:"column:front_title"`
	BackTitle    *string        `gorm:"column:back_title"`
	EmployeeType string         `gorm:"column:employee_type"`
	Profession   string         `gorm:"column:profession"`
	UnitID       *int64         `gorm:"column:unit_id"`
	Status       string         `gorm:"column:status"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName memetakan ke tabel employees.
func (Employee) TableName() string { return "employees" }

// Polyclinic (ringkas).
type Polyclinic struct {
	ID   int64  `gorm:"primaryKey"`
	Code string `gorm:"column:code"`
	Name string `gorm:"column:name"`
}

// TableName memetakan ke tabel polyclinics.
func (Polyclinic) TableName() string { return "polyclinics" }

package doctor_salary

import (
	"time"

	"github.com/shopspring/decimal"
)

// ---------- Skema gaji dokter ----------

// SalaryConfigQuery adalah filter daftar konfigurasi gaji.
type SalaryConfigQuery struct {
	Search     string
	SchemeType string
	ActiveOnly bool
	EmployeeID int64
	Page       int
	PerPage    int
	SortBy     string
	SortDir    string
}

// SalaryConfigRequest dipakai create/update konfigurasi gaji dokter.
// Nilai uang dikirim sebagai angka atau string desimal ("15000000.00").
type SalaryConfigRequest struct {
	EmployeeID              int64           `json:"employee_id" binding:"required,gt=0"`
	SchemeType              string          `json:"scheme_type" binding:"required,oneof=TETAP MITRA"`
	BaseSalary              decimal.Decimal `json:"base_salary"`
	FunctionalAllowance     decimal.Decimal `json:"functional_allowance"`
	DutyPayPerShift         decimal.Decimal `json:"duty_pay_per_shift"`
	OncallPayPerShift       decimal.Decimal `json:"oncall_pay_per_shift"`
	MedicalFeeEnabled       *bool           `json:"medical_fee_enabled"`
	FeeForServicePct        decimal.Decimal `json:"fee_for_service_pct"`
	MinimumGuarantee        decimal.Decimal `json:"minimum_guarantee"`
	MinimumGuaranteeEnabled bool            `json:"minimum_guarantee_enabled"`
	TaxMethod               string          `json:"tax_method" binding:"omitempty,oneof=TER PROGRESIF TENAGA_AHLI NONE"`
	EffectiveFrom           string          `json:"effective_from" binding:"required"`
	EffectiveTo             *string         `json:"effective_to"`
	IsActive                *bool           `json:"is_active"`
}

// EmployeeBrief ringkasan pegawai.
type EmployeeBrief struct {
	ID           int64  `json:"id"`
	EmployeeNo   string `json:"employee_no"`
	FullName     string `json:"full_name"`
	DisplayName  string `json:"display_name"`
	EmployeeType string `json:"employee_type"`
	Profession   string `json:"profession"`
}

// SalaryConfigResponse adalah konfigurasi gaji dokter. Nilai uang berupa string desimal 2 digit (presisi penuh).
type SalaryConfigResponse struct {
	ID                      int64          `json:"id"`
	Employee                *EmployeeBrief `json:"employee"`
	SchemeType              string         `json:"scheme_type"`
	BaseSalary              string         `json:"base_salary"`
	FunctionalAllowance     string         `json:"functional_allowance"`
	DutyPayPerShift         string         `json:"duty_pay_per_shift"`
	OncallPayPerShift       string         `json:"oncall_pay_per_shift"`
	MedicalFeeEnabled       bool           `json:"medical_fee_enabled"`
	FeeForServicePct        string         `json:"fee_for_service_pct"`
	MinimumGuarantee        string         `json:"minimum_guarantee"`
	MinimumGuaranteeEnabled bool           `json:"minimum_guarantee_enabled"`
	TaxMethod               string         `json:"tax_method"`
	EffectiveFrom           string         `json:"effective_from"`
	EffectiveTo             *string        `json:"effective_to"`
	IsActive                bool           `json:"is_active"`
	IsCurrent               bool           `json:"is_current"`
	MonthlyFixed            string         `json:"monthly_fixed"`
	UpdatedAt               time.Time      `json:"updated_at"`
}

// SimulateSalaryRequest menghitung perkiraan penghasilan dokter satu bulan.
// Bila duty_shifts/oncall_shifts kosong dan period_year+period_month diisi, jumlah shift dihitung dari roster (status HADIR).
type SimulateSalaryRequest struct {
	EmployeeID      int64           `json:"employee_id" binding:"required,gt=0"`
	MedicalFeeGross decimal.Decimal `json:"medical_fee_gross"`
	DutyShifts      *int            `json:"duty_shifts" binding:"omitempty,min=0,max=62"`
	OncallShifts    *int            `json:"oncall_shifts" binding:"omitempty,min=0,max=62"`
	PeriodYear      *int            `json:"period_year" binding:"omitempty,min=2000,max=2100"`
	PeriodMonth     *int            `json:"period_month" binding:"omitempty,min=1,max=12"`
}

// SimulationLine adalah satu komponen hasil simulasi.
type SimulationLine struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	Basis  string `json:"basis"`
	Amount string `json:"amount"`
}

// SimulateSalaryResponse hasil simulasi.
type SimulateSalaryResponse struct {
	Employee     *EmployeeBrief   `json:"employee"`
	SchemeType   string           `json:"scheme_type"`
	TaxMethod    string           `json:"tax_method"`
	DutyShifts   int              `json:"duty_shifts"`
	OncallShifts int              `json:"oncall_shifts"`
	Lines        []SimulationLine `json:"lines"`
	GrossTotal   string           `json:"gross_total"`
	Note         string           `json:"note"`
}

// ---------- Aturan jasa medis ----------

// FeeRuleQuery adalah filter aturan jasa medis.
type FeeRuleQuery struct {
	EmployeeID int64
	RoleType   string
	ActiveOnly bool
	Page       int
	PerPage    int
}

// FeeRuleRequest dipakai create/update aturan pembagian jasa medis.
type FeeRuleRequest struct {
	EmployeeID     *int64           `json:"employee_id"`
	PolyclinicID   *int64           `json:"polyclinic_id"`
	RoleType       string           `json:"role_type" binding:"required,oneof=DPJP KONSULEN OPERATOR ASISTEN ANESTESI PENATA_ANESTESI VISITE RADIOLOG PATOLOG"`
	ServiceGroup   string           `json:"service_group" binding:"required,max=30"`
	PayerType      string           `json:"payer_type" binding:"required,max=20"`
	SharePct       decimal.Decimal  `json:"share_pct"`
	FixedAmount    *decimal.Decimal `json:"fixed_amount"`
	ReleaseTrigger string           `json:"release_trigger" binding:"required,oneof=BILL_PAID CLAIM_PAID"`
	EffectiveFrom  string           `json:"effective_from" binding:"required"`
	EffectiveTo    *string          `json:"effective_to"`
	IsActive       *bool            `json:"is_active"`
}

// RefItem ringkasan referensi.
type RefItem struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// FeeRuleResponse adalah aturan jasa medis.
type FeeRuleResponse struct {
	ID             int64          `json:"id"`
	Employee       *EmployeeBrief `json:"employee"`
	Polyclinic     *RefItem       `json:"polyclinic"`
	RoleType       string         `json:"role_type"`
	ServiceGroup   string         `json:"service_group"`
	PayerType      string         `json:"payer_type"`
	SharePct       string         `json:"share_pct"`
	FixedAmount    *string        `json:"fixed_amount"`
	ReleaseTrigger string         `json:"release_trigger"`
	EffectiveFrom  string         `json:"effective_from"`
	EffectiveTo    *string        `json:"effective_to"`
	IsActive       bool           `json:"is_active"`
}

// ---------- Remunerasi non-dokter ----------

// RemunIndexRequest dipakai create/update indeks poin remunerasi.
type RemunIndexRequest struct {
	Category string          `json:"category" binding:"required,oneof=JABATAN RISIKO KEGAWATAN PENDIDIKAN MASA_KERJA KPI TEMPAT_TUGAS"`
	Code     string          `json:"code" binding:"required,min=2,max=30"`
	Name     string          `json:"name" binding:"required,min=2,max=150"`
	Points   decimal.Decimal `json:"points"`
	IsActive *bool           `json:"is_active"`
}

// RemunIndexResponse adalah indeks poin.
type RemunIndexResponse struct {
	ID        int64  `json:"id"`
	Category  string `json:"category"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Points    string `json:"points"`
	IsActive  bool   `json:"is_active"`
	UsedCount int64  `json:"used_count"`
}

// SetEmployeeIndicesRequest mengganti indeks poin pegawai mulai tanggal tertentu (maksimal satu indeks per kategori).
type SetEmployeeIndicesRequest struct {
	EffectiveFrom string  `json:"effective_from" binding:"required"`
	IndexIDs      []int64 `json:"index_ids"`
}

// EmployeeIndexResponse adalah indeks yang melekat pada pegawai.
type EmployeeIndexResponse struct {
	ID            int64   `json:"id"`
	IndexID       int64   `json:"index_id"`
	Category      string  `json:"category"`
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	Points        string  `json:"points"`
	EffectiveFrom string  `json:"effective_from"`
	EffectiveTo   *string `json:"effective_to"`
}

// RemunPointsQuery adalah filter rekap poin pegawai non-dokter.
type RemunPointsQuery struct {
	Search  string
	UnitID  int64
	AsOf    time.Time
	Page    int
	PerPage int
}

// RemunPointsRow adalah rekap poin satu pegawai.
type RemunPointsRow struct {
	EmployeeID  int64   `json:"employee_id"`
	EmployeeNo  string  `json:"employee_no"`
	FullName    string  `json:"full_name"`
	Profession  string  `json:"profession"`
	UnitName    *string `json:"unit_name"`
	TotalPoints string  `json:"total_points"`
	IndexCount  int     `json:"index_count"`
	Breakdown   string  `json:"breakdown"`
}

// KPIItem adalah nilai KPI satu pegawai.
type KPIItem struct {
	EmployeeID int64           `json:"employee_id" binding:"required,gt=0"`
	Score      decimal.Decimal `json:"score"`
	Notes      *string         `json:"notes" binding:"omitempty,max=255"`
}

// SetKPIRequest menyimpan nilai KPI bulanan (upsert).
type SetKPIRequest struct {
	PeriodYear  int       `json:"period_year" binding:"required,min=2000,max=2100"`
	PeriodMonth int       `json:"period_month" binding:"required,min=1,max=12"`
	Items       []KPIItem `json:"items" binding:"required,min=1,dive"`
}

// KPIResponse adalah nilai KPI tersimpan.
type KPIResponse struct {
	EmployeeID  int64   `json:"employee_id"`
	PeriodYear  int16   `json:"period_year"`
	PeriodMonth int16   `json:"period_month"`
	Score       string  `json:"score"`
	Notes       *string `json:"notes"`
}

// SimulateRemunRequest menghitung pembagian dana jasa pelayanan non-dokter berbasis poin.
type SimulateRemunRequest struct {
	PoolAmount  decimal.Decimal `json:"pool_amount"`
	PeriodYear  int             `json:"period_year" binding:"required,min=2000,max=2100"`
	PeriodMonth int             `json:"period_month" binding:"required,min=1,max=12"`
	UnitID      *int64          `json:"unit_id"`
}

// RemunAllocation adalah hasil pembagian untuk satu pegawai.
type RemunAllocation struct {
	EmployeeID     int64   `json:"employee_id"`
	EmployeeNo     string  `json:"employee_no"`
	FullName       string  `json:"full_name"`
	Profession     string  `json:"profession"`
	BasePoints     string  `json:"base_points"`
	KPIScore       *string `json:"kpi_score"`
	KPIFactor      string  `json:"kpi_factor"`
	WeightedPoints string  `json:"weighted_points"`
	Amount         string  `json:"amount"`
}

// SimulateRemunResponse hasil simulasi remunerasi.
type SimulateRemunResponse struct {
	PoolAmount     string            `json:"pool_amount"`
	TotalPoints    string            `json:"total_points"`
	PointValue     string            `json:"point_value"`
	EmployeeCount  int               `json:"employee_count"`
	DistributedSum string            `json:"distributed_sum"`
	Allocations    []RemunAllocation `json:"allocations"`
}

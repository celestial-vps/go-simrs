package doctor_salary

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

var (
	hundred    = decimal.NewFromInt(100)
	maxMoney   = decimal.RequireFromString("9999999999999999.99") // batas NUMERIC(18,2)
	payerTypes = map[string]bool{"*": true, "UMUM": true, "BPJS": true, "ASURANSI": true, "KORPORAT": true, "TPA": true, "CSR": true, "PEMERINTAH": true, "PEGAWAI": true}
)

// Service adalah logika bisnis konfigurasi gaji dokter & remunerasi.
type Service interface {
	ListConfigs(ctx context.Context, q SalaryConfigQuery) ([]SalaryConfigResponse, int64, error)
	GetConfig(ctx context.Context, id int64) (*SalaryConfigResponse, error)
	ActiveConfig(ctx context.Context, employeeID int64) (*SalaryConfigResponse, error)
	CreateConfig(ctx context.Context, req SalaryConfigRequest) (*SalaryConfigResponse, error)
	UpdateConfig(ctx context.Context, id int64, req SalaryConfigRequest) (*SalaryConfigResponse, error)
	DeleteConfig(ctx context.Context, id int64) error
	Simulate(ctx context.Context, req SimulateSalaryRequest) (*SimulateSalaryResponse, error)

	ListFeeRules(ctx context.Context, q FeeRuleQuery) ([]FeeRuleResponse, int64, error)
	CreateFeeRule(ctx context.Context, req FeeRuleRequest) (*FeeRuleResponse, error)
	UpdateFeeRule(ctx context.Context, id int64, req FeeRuleRequest) (*FeeRuleResponse, error)
	DeleteFeeRule(ctx context.Context, id int64) error

	ListIndices(ctx context.Context, category string, activeOnly bool) ([]RemunIndexResponse, error)
	CreateIndex(ctx context.Context, req RemunIndexRequest) (*RemunIndexResponse, error)
	UpdateIndex(ctx context.Context, id int64, req RemunIndexRequest) (*RemunIndexResponse, error)
	DeleteIndex(ctx context.Context, id int64) error
	EmployeeIndices(ctx context.Context, employeeID int64) ([]EmployeeIndexResponse, error)
	SetEmployeeIndices(ctx context.Context, employeeID int64, req SetEmployeeIndicesRequest) ([]EmployeeIndexResponse, error)
	PointsSummary(ctx context.Context, q RemunPointsQuery) ([]RemunPointsRow, int64, error)
	ListKPI(ctx context.Context, year, month int) ([]KPIResponse, error)
	SetKPI(ctx context.Context, userID int64, req SetKPIRequest) ([]KPIResponse, error)
	SimulateRemun(ctx context.Context, req SimulateRemunRequest) (*SimulateRemunResponse, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

// ================================================================ Skema gaji dokter

func (s *service) ListConfigs(ctx context.Context, q SalaryConfigQuery) ([]SalaryConfigResponse, int64, error) {
	rows, total, err := s.repo.ListConfigs(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	today := response.Today()
	out := make([]SalaryConfigResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toConfigResponse(&rows[i], today))
	}
	return out, total, nil
}

func (s *service) GetConfig(ctx context.Context, id int64) (*SalaryConfigResponse, error) {
	c, err := s.repo.GetConfig(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	r := toConfigResponse(c, response.Today())
	return &r, nil
}

func (s *service) ActiveConfig(ctx context.Context, employeeID int64) (*SalaryConfigResponse, error) {
	c, err := s.repo.ActiveConfig(ctx, employeeID, response.Today())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NewError(404, "Dokter belum memiliki konfigurasi gaji yang berlaku")
		}
		return nil, err
	}
	r := toConfigResponse(c, response.Today())
	return &r, nil
}

func (s *service) CreateConfig(ctx context.Context, req SalaryConfigRequest) (*SalaryConfigResponse, error) {
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		c := &DoctorSalaryConfig{IsActive: true}
		if err := s.applyConfig(ctx, repo, c, req); err != nil {
			return err
		}
		// Kunci seluruh konfigurasi dokter ini agar penutupan periode lama aman dari proses paralel.
		existing, err := repo.LockConfigsForEmployee(ctx, c.EmployeeID)
		if err != nil {
			return err
		}
		for i := range existing {
			e := existing[i]
			if !e.IsActive {
				continue
			}
			// Konfigurasi lama yang masih berlaku tanpa batas ditutup sehari sebelum konfigurasi baru.
			if e.EffectiveTo == nil && e.EffectiveFrom.Before(c.EffectiveFrom) {
				if err := repo.CloseConfig(ctx, e.ID, c.EffectiveFrom.AddDate(0, 0, -1)); err != nil {
					return err
				}
				continue
			}
			if overlaps(e.EffectiveFrom, e.EffectiveTo, c.EffectiveFrom, c.EffectiveTo) {
				return response.Unprocessable("Periode berlaku bentrok dengan konfigurasi lain",
					map[string]string{"effective_from": fmt.Sprintf("Bentrok dengan konfigurasi mulai %s", e.EffectiveFrom.Format("02-01-2006"))})
			}
		}
		if err := repo.CreateConfig(ctx, c); err != nil {
			return err
		}
		id = c.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetConfig(ctx, id)
}

func (s *service) UpdateConfig(ctx context.Context, id int64, req SalaryConfigRequest) (*SalaryConfigResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		current, err := repo.GetConfig(ctx, id)
		if err != nil {
			return notFoundOr(err)
		}
		if req.EmployeeID != current.EmployeeID {
			return response.Unprocessable("Dokter pada konfigurasi tidak dapat diganti", map[string]string{"employee_id": "Buat konfigurasi baru untuk dokter lain"})
		}
		existing, err := repo.LockConfigsForEmployee(ctx, current.EmployeeID)
		if err != nil {
			return err
		}
		current.Employee = nil
		if err := s.applyConfig(ctx, repo, current, req); err != nil {
			return err
		}
		if current.IsActive {
			for i := range existing {
				e := existing[i]
				if e.ID == id || !e.IsActive {
					continue
				}
				if overlaps(e.EffectiveFrom, e.EffectiveTo, current.EffectiveFrom, current.EffectiveTo) {
					return response.Unprocessable("Periode berlaku bentrok dengan konfigurasi lain",
						map[string]string{"effective_from": fmt.Sprintf("Bentrok dengan konfigurasi mulai %s", e.EffectiveFrom.Format("02-01-2006"))})
				}
			}
		}
		return repo.SaveConfig(ctx, current)
	})
	if err != nil {
		return nil, err
	}
	return s.GetConfig(ctx, id)
}

func (s *service) DeleteConfig(ctx context.Context, id int64) error {
	if _, err := s.repo.GetConfig(ctx, id); err != nil {
		return notFoundOr(err)
	}
	return s.repo.SoftDeleteConfig(ctx, id)
}

func (s *service) applyConfig(ctx context.Context, repo Repository, c *DoctorSalaryConfig, req SalaryConfigRequest) error {
	emp, err := repo.GetEmployee(ctx, req.EmployeeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Unprocessable("Pegawai tidak ditemukan", map[string]string{"employee_id": "Pegawai tidak ditemukan"})
		}
		return err
	}
	isDoctor, err := repo.IsDoctor(ctx, emp.ID)
	if err != nil {
		return err
	}
	from, err := response.ParseDate("effective_from", req.EffectiveFrom)
	if err != nil {
		return err
	}
	to, err := response.ParseOptionalDate("effective_to", req.EffectiveTo)
	if err != nil {
		return err
	}

	f := map[string]string{}
	if !isDoctor {
		f["employee_id"] = "Pegawai bukan dokter (belum memiliki profil dokter)"
	}
	if req.SchemeType == "MITRA" && emp.EmployeeType != "MITRA" {
		f["scheme_type"] = "Skema MITRA hanya untuk dokter berstatus MITRA"
	}
	if req.SchemeType == "TETAP" && emp.EmployeeType == "MITRA" {
		f["scheme_type"] = "Dokter berstatus MITRA harus memakai skema MITRA"
	}
	if to != nil && to.Before(from) {
		f["effective_to"] = "Harus sama atau setelah tanggal mulai"
	}
	money := map[string]decimal.Decimal{
		"base_salary": req.BaseSalary, "functional_allowance": req.FunctionalAllowance, "duty_pay_per_shift": req.DutyPayPerShift,
		"oncall_pay_per_shift": req.OncallPayPerShift, "minimum_guarantee": req.MinimumGuarantee,
	}
	for k, v := range money {
		if v.IsNegative() {
			f[k] = "Tidak boleh negatif"
		} else if v.GreaterThan(maxMoney) {
			f[k] = "Nilai terlalu besar"
		} else if !v.Equal(v.Round(2)) {
			f[k] = "Maksimal 2 angka desimal"
		}
	}
	pct := req.FeeForServicePct
	if pct.IsNegative() || pct.GreaterThan(hundred) {
		f["fee_for_service_pct"] = "Harus di antara 0 dan 100"
	}

	switch req.SchemeType {
	case "TETAP":
		if !req.BaseSalary.IsPositive() {
			f["base_salary"] = "Gaji pokok dokter tetap wajib diisi"
		}
		if !pct.IsZero() {
			f["fee_for_service_pct"] = "Dokter tetap tidak memakai fee for service; jasa medis diatur lewat aturan jasa medis"
		}
		if req.MinimumGuaranteeEnabled {
			f["minimum_guarantee_enabled"] = "Minimum guarantee hanya untuk dokter mitra"
		}
	case "MITRA":
		if !pct.IsPositive() {
			f["fee_for_service_pct"] = "Persentase fee for service wajib lebih dari 0"
		}
		for _, k := range []string{"base_salary", "functional_allowance", "duty_pay_per_shift", "oncall_pay_per_shift"} {
			if !money[k].IsZero() {
				f[k] = "Dokter mitra dibayar murni fee for service (isi 0)"
			}
		}
		if req.MinimumGuaranteeEnabled && !req.MinimumGuarantee.IsPositive() {
			f["minimum_guarantee"] = "Nilai minimum guarantee wajib diisi"
		}
	}
	taxMethod := req.TaxMethod
	if taxMethod == "" {
		taxMethod = map[string]string{"TETAP": "TER", "MITRA": "TENAGA_AHLI"}[req.SchemeType]
	}
	if req.SchemeType == "MITRA" && (taxMethod == "TER" || taxMethod == "PROGRESIF") {
		f["tax_method"] = "Dokter mitra dipotong PPh 21 Tenaga Ahli (bukan pegawai)"
	}
	if req.SchemeType == "TETAP" && taxMethod == "TENAGA_AHLI" {
		f["tax_method"] = "Dokter tetap dipotong PPh 21 pegawai (TER/progresif)"
	}
	if len(f) > 0 {
		return response.Unprocessable("Konfigurasi gaji tidak valid", f)
	}

	c.EmployeeID = req.EmployeeID
	c.SchemeType = req.SchemeType
	c.BaseSalary = req.BaseSalary.Round(2)
	c.FunctionalAllowance = req.FunctionalAllowance.Round(2)
	c.DutyPayPerShift = req.DutyPayPerShift.Round(2)
	c.OncallPayPerShift = req.OncallPayPerShift.Round(2)
	c.FeeForServicePct = pct.Round(2)
	c.MinimumGuaranteeEnabled = req.SchemeType == "MITRA" && req.MinimumGuaranteeEnabled
	if c.MinimumGuaranteeEnabled {
		c.MinimumGuarantee = req.MinimumGuarantee.Round(2)
	} else {
		c.MinimumGuarantee = decimal.Zero
	}
	c.MedicalFeeEnabled = req.SchemeType == "MITRA" || req.MedicalFeeEnabled == nil || *req.MedicalFeeEnabled
	c.TaxMethod = taxMethod
	c.EffectiveFrom = from
	c.EffectiveTo = to
	if req.IsActive != nil {
		c.IsActive = *req.IsActive
	}
	return nil
}

// Simulate menghitung perkiraan bruto penghasilan dokter satu bulan berdasarkan konfigurasi yang berlaku.
func (s *service) Simulate(ctx context.Context, req SimulateSalaryRequest) (*SimulateSalaryResponse, error) {
	if req.MedicalFeeGross.IsNegative() {
		return nil, response.Unprocessable("Nilai jasa medis tidak boleh negatif", map[string]string{"medical_fee_gross": "Tidak boleh negatif"})
	}
	on := response.Today()
	var periodFrom, periodTo time.Time
	hasPeriod := req.PeriodYear != nil && req.PeriodMonth != nil
	if hasPeriod {
		periodFrom = time.Date(*req.PeriodYear, time.Month(*req.PeriodMonth), 1, 0, 0, 0, 0, time.Local)
		periodTo = periodFrom.AddDate(0, 1, -1)
		on = periodTo
	}
	cfg, err := s.repo.ActiveConfig(ctx, req.EmployeeID, on)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.Unprocessable("Dokter belum memiliki konfigurasi gaji yang berlaku pada periode tersebut", map[string]string{"employee_id": "Konfigurasi tidak ditemukan"})
		}
		return nil, err
	}

	duty, oncall := 0, 0
	if hasPeriod && (req.DutyShifts == nil || req.OncallShifts == nil) {
		d, o, err := s.repo.CountRosterShifts(ctx, req.EmployeeID, periodFrom, periodTo)
		if err != nil {
			return nil, err
		}
		duty, oncall = d, o
	}
	if req.DutyShifts != nil {
		duty = *req.DutyShifts
	}
	if req.OncallShifts != nil {
		oncall = *req.OncallShifts
	}

	gross := req.MedicalFeeGross.Round(2)
	var lines []SimulationLine
	add := func(code, label, basis string, amount decimal.Decimal) {
		lines = append(lines, SimulationLine{Code: code, Label: label, Basis: basis, Amount: amount.Round(2).StringFixed(2)})
	}
	total := decimal.Zero
	note := ""

	switch cfg.SchemeType {
	case "TETAP":
		dutyAmt := cfg.DutyPayPerShift.Mul(decimal.NewFromInt(int64(duty)))
		oncallAmt := cfg.OncallPayPerShift.Mul(decimal.NewFromInt(int64(oncall)))
		add("GAJI_POKOK", "Gaji pokok", "Tetap bulanan", cfg.BaseSalary)
		add("TUNJ_FUNGSIONAL", "Tunjangan fungsional", "Tetap bulanan", cfg.FunctionalAllowance)
		add("UANG_JAGA", "Uang jaga", fmt.Sprintf("%d shift x %s", duty, cfg.DutyPayPerShift.StringFixed(2)), dutyAmt)
		add("UANG_ONCALL", "Uang on-call", fmt.Sprintf("%d shift x %s", oncall, cfg.OncallPayPerShift.StringFixed(2)), oncallAmt)
		total = cfg.BaseSalary.Add(cfg.FunctionalAllowance).Add(dutyAmt).Add(oncallAmt)
		if cfg.MedicalFeeEnabled {
			add("JASA_MEDIS", "Jasa medis", "Komponen jasa medis dari billing lunas/klaim cair", gross)
			total = total.Add(gross)
		} else {
			note = "Jasa medis tidak dibayarkan pada skema ini."
		}
	case "MITRA":
		fee := gross.Mul(cfg.FeeForServicePct).Div(hundred).Round(2)
		add("FEE_FOR_SERVICE", "Fee for service", fmt.Sprintf("%s%% x %s", cfg.FeeForServicePct.StringFixed(2), gross.StringFixed(2)), fee)
		total = fee
		if cfg.MinimumGuaranteeEnabled && fee.LessThan(cfg.MinimumGuarantee) {
			topup := cfg.MinimumGuarantee.Sub(fee)
			add("MG_TOPUP", "Top-up minimum guarantee", "Minimum guarantee "+cfg.MinimumGuarantee.StringFixed(2), topup)
			total = cfg.MinimumGuarantee
			note = "Fee di bawah minimum guarantee; selisih dibayar sebagai top-up."
		}
	}
	if note == "" {
		note = "Nilai bruto sebelum PPh 21 (" + cfg.TaxMethod + ") dan potongan BPJS. Perhitungan final dilakukan modul payroll."
	}

	r := &SimulateSalaryResponse{
		Employee: toEmployeeBrief(cfg.Employee), SchemeType: cfg.SchemeType, TaxMethod: cfg.TaxMethod,
		DutyShifts: duty, OncallShifts: oncall, Lines: lines, GrossTotal: total.Round(2).StringFixed(2), Note: note,
	}
	return r, nil
}

// ================================================================ Aturan jasa medis

func (s *service) ListFeeRules(ctx context.Context, q FeeRuleQuery) ([]FeeRuleResponse, int64, error) {
	rows, total, err := s.repo.ListFeeRules(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]FeeRuleResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toFeeRuleResponse(&rows[i]))
	}
	return out, total, nil
}

func (s *service) CreateFeeRule(ctx context.Context, req FeeRuleRequest) (*FeeRuleResponse, error) {
	x := &DoctorFeeRule{IsActive: true}
	if err := s.applyFeeRule(ctx, x, req); err != nil {
		return nil, err
	}
	if err := s.repo.CreateFeeRule(ctx, x); err != nil {
		return nil, err
	}
	saved, err := s.repo.GetFeeRule(ctx, x.ID)
	if err != nil {
		return nil, err
	}
	r := toFeeRuleResponse(saved)
	return &r, nil
}

func (s *service) UpdateFeeRule(ctx context.Context, id int64, req FeeRuleRequest) (*FeeRuleResponse, error) {
	x, err := s.repo.GetFeeRule(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	x.Employee, x.Polyclinic = nil, nil
	if err := s.applyFeeRule(ctx, x, req); err != nil {
		return nil, err
	}
	if err := s.repo.SaveFeeRule(ctx, x); err != nil {
		return nil, err
	}
	saved, err := s.repo.GetFeeRule(ctx, id)
	if err != nil {
		return nil, err
	}
	r := toFeeRuleResponse(saved)
	return &r, nil
}

func (s *service) DeleteFeeRule(ctx context.Context, id int64) error {
	if _, err := s.repo.GetFeeRule(ctx, id); err != nil {
		return notFoundOr(err)
	}
	return s.repo.SoftDeleteFeeRule(ctx, id)
}

func (s *service) applyFeeRule(ctx context.Context, x *DoctorFeeRule, req FeeRuleRequest) error {
	from, err := response.ParseDate("effective_from", req.EffectiveFrom)
	if err != nil {
		return err
	}
	to, err := response.ParseOptionalDate("effective_to", req.EffectiveTo)
	if err != nil {
		return err
	}
	f := map[string]string{}
	group := strings.ToUpper(strings.TrimSpace(req.ServiceGroup))
	payer := strings.ToUpper(strings.TrimSpace(req.PayerType))
	if group == "" {
		group = "*"
	}
	if payer == "" {
		payer = "*"
	}
	if group != "*" {
		if ok, err := s.repo.TariffGroupExists(ctx, group); err != nil {
			return err
		} else if !ok {
			f["service_group"] = "Kelompok tarif tidak ditemukan (gunakan * untuk semua)"
		}
	}
	if !payerTypes[payer] {
		f["payer_type"] = "Jenis penjamin tidak dikenal (gunakan * untuk semua)"
	}
	if req.SharePct.IsNegative() || req.SharePct.GreaterThan(hundred) {
		f["share_pct"] = "Harus di antara 0 dan 100"
	}
	if req.FixedAmount != nil && req.FixedAmount.IsNegative() {
		f["fixed_amount"] = "Tidak boleh negatif"
	}
	if req.SharePct.IsZero() && (req.FixedAmount == nil || req.FixedAmount.IsZero()) {
		f["share_pct"] = "Isi persentase bagi hasil atau nominal tetap"
	}
	if to != nil && to.Before(from) {
		f["effective_to"] = "Harus sama atau setelah tanggal mulai"
	}
	if req.EmployeeID != nil {
		if ok, err := s.repo.IsDoctor(ctx, *req.EmployeeID); err != nil {
			return err
		} else if !ok {
			f["employee_id"] = "Pegawai bukan dokter"
		}
	}
	if req.PolyclinicID != nil {
		if ok, err := s.repo.PolyclinicExists(ctx, *req.PolyclinicID); err != nil {
			return err
		} else if !ok {
			f["polyclinic_id"] = "Poliklinik tidak ditemukan"
		}
	}
	if len(f) > 0 {
		return response.Unprocessable("Aturan jasa medis tidak valid", f)
	}
	x.EmployeeID = req.EmployeeID
	x.PolyclinicID = req.PolyclinicID
	x.RoleType = req.RoleType
	x.ServiceGroup = group
	x.PayerType = payer
	x.SharePct = req.SharePct.Round(3)
	if req.FixedAmount != nil && req.FixedAmount.IsPositive() {
		v := req.FixedAmount.Round(2)
		x.FixedAmount = &v
	} else {
		x.FixedAmount = nil
	}
	x.ReleaseTrigger = req.ReleaseTrigger
	x.EffectiveFrom = from
	x.EffectiveTo = to
	if req.IsActive != nil {
		x.IsActive = *req.IsActive
	}
	if x.IsActive {
		if dup, err := s.repo.DuplicateFeeRule(ctx, x); err != nil {
			return err
		} else if dup {
			return response.Unprocessable("Sudah ada aturan aktif dengan kombinasi dan periode yang sama",
				map[string]string{"role_type": "Kombinasi dokter/poli/peran/kelompok/penjamin sudah ada pada periode ini"})
		}
	}
	return nil
}

// ================================================================ Indeks remunerasi

func (s *service) ListIndices(ctx context.Context, category string, activeOnly bool) ([]RemunIndexResponse, error) {
	rows, err := s.repo.ListIndices(ctx, category, activeOnly)
	if err != nil {
		return nil, err
	}
	usage, err := s.repo.IndexUsage(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RemunIndexResponse, 0, len(rows))
	for i := range rows {
		r := toIndexResponse(&rows[i])
		r.UsedCount = usage[rows[i].ID]
		out = append(out, r)
	}
	return out, nil
}

func (s *service) CreateIndex(ctx context.Context, req RemunIndexRequest) (*RemunIndexResponse, error) {
	x := &RemunIndex{IsActive: true}
	if err := s.applyIndex(ctx, x, req, 0); err != nil {
		return nil, err
	}
	if err := s.repo.CreateIndex(ctx, x); err != nil {
		return nil, err
	}
	r := toIndexResponse(x)
	return &r, nil
}

func (s *service) UpdateIndex(ctx context.Context, id int64, req RemunIndexRequest) (*RemunIndexResponse, error) {
	x, err := s.repo.GetIndex(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if err := s.applyIndex(ctx, x, req, id); err != nil {
		return nil, err
	}
	if err := s.repo.SaveIndex(ctx, x); err != nil {
		return nil, err
	}
	r := toIndexResponse(x)
	return &r, nil
}

func (s *service) DeleteIndex(ctx context.Context, id int64) error {
	if _, err := s.repo.GetIndex(ctx, id); err != nil {
		return notFoundOr(err)
	}
	usage, err := s.repo.IndexUsage(ctx)
	if err != nil {
		return err
	}
	if usage[id] > 0 {
		return response.Conflict(fmt.Sprintf("Indeks masih dipakai %d pegawai; nonaktifkan saja", usage[id]))
	}
	if err := s.repo.DeleteIndex(ctx, id); err != nil {
		// Riwayat penetapan lama masih merujuk indeks ini.
		return response.Conflict("Indeks memiliki riwayat penetapan; nonaktifkan saja")
	}
	return nil
}

func (s *service) applyIndex(ctx context.Context, x *RemunIndex, req RemunIndexRequest, exceptID int64) error {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	f := map[string]string{}
	if dup, err := s.repo.IndexCodeExists(ctx, req.Category, code, exceptID); err != nil {
		return err
	} else if dup {
		f["code"] = "Kode sudah dipakai pada kategori ini"
	}
	if !req.Points.IsPositive() {
		f["points"] = "Poin harus lebih dari 0"
	} else if req.Points.GreaterThan(decimal.NewFromInt(99999999)) {
		f["points"] = "Poin terlalu besar"
	}
	if len(f) > 0 {
		return response.Unprocessable("Indeks remunerasi tidak valid", f)
	}
	x.Category = req.Category
	x.Code = code
	x.Name = strings.TrimSpace(req.Name)
	x.Points = req.Points.Round(2)
	if req.IsActive != nil {
		x.IsActive = *req.IsActive
	}
	return nil
}

func (s *service) EmployeeIndices(ctx context.Context, employeeID int64) ([]EmployeeIndexResponse, error) {
	if _, err := s.repo.GetEmployee(ctx, employeeID); err != nil {
		return nil, notFoundOr(err)
	}
	rows, err := s.repo.EmployeeIndices(ctx, employeeID, nil)
	if err != nil {
		return nil, err
	}
	out := make([]EmployeeIndexResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toEmployeeIndexResponse(&rows[i]))
	}
	return out, nil
}

func (s *service) SetEmployeeIndices(ctx context.Context, employeeID int64, req SetEmployeeIndicesRequest) ([]EmployeeIndexResponse, error) {
	from, err := response.ParseDate("effective_from", req.EffectiveFrom)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if err := tx.Exec("SELECT id FROM employees WHERE id = ? AND deleted_at IS NULL FOR UPDATE", employeeID).Error; err != nil {
			return err
		}
		if _, err := repo.GetEmployee(ctx, employeeID); err != nil {
			return notFoundOr(err)
		}
		if isDoctor, err := repo.IsDoctor(ctx, employeeID); err != nil {
			return err
		} else if isDoctor {
			return response.Unprocessable("Remunerasi poin hanya untuk tenaga non-dokter; dokter memakai skema gaji & jasa medis", map[string]string{"employee_id": "Pegawai adalah dokter"})
		}
		ids := uniqueIDs(req.IndexIDs)
		indices, err := repo.GetIndices(ctx, ids)
		if err != nil {
			return err
		}
		if len(indices) != len(ids) {
			return response.Unprocessable("Terdapat indeks yang tidak ditemukan", map[string]string{"index_ids": "Indeks tidak ditemukan"})
		}
		perCategory := map[string]string{}
		for _, ix := range indices {
			if !ix.IsActive {
				return response.Unprocessable("Indeks "+ix.Code+" nonaktif", map[string]string{"index_ids": "Indeks nonaktif"})
			}
			if prev, dup := perCategory[ix.Category]; dup {
				return response.Unprocessable("Maksimal satu indeks per kategori", map[string]string{"index_ids": fmt.Sprintf("Kategori %s: %s dan %s", ix.Category, prev, ix.Code)})
			}
			perCategory[ix.Category] = ix.Code
		}
		return repo.ReplaceEmployeeIndices(ctx, employeeID, from, ids)
	})
	if err != nil {
		return nil, err
	}
	return s.EmployeeIndices(ctx, employeeID)
}

func (s *service) PointsSummary(ctx context.Context, q RemunPointsQuery) ([]RemunPointsRow, int64, error) {
	if q.AsOf.IsZero() {
		q.AsOf = response.Today()
	}
	rows, total, err := s.repo.PointsSummary(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		if d, err := decimal.NewFromString(rows[i].TotalPoints); err == nil {
			rows[i].TotalPoints = d.StringFixed(2)
		}
	}
	if rows == nil {
		rows = []RemunPointsRow{}
	}
	return rows, total, nil
}

func (s *service) ListKPI(ctx context.Context, year, month int) ([]KPIResponse, error) {
	if year < 2000 || month < 1 || month > 12 {
		return nil, response.BadRequest("Periode tidak valid")
	}
	rows, err := s.repo.ListKPI(ctx, year, month)
	if err != nil {
		return nil, err
	}
	out := make([]KPIResponse, 0, len(rows))
	for _, k := range rows {
		out = append(out, KPIResponse{EmployeeID: k.EmployeeID, PeriodYear: k.PeriodYear, PeriodMonth: k.PeriodMonth, Score: k.KPIScore.StringFixed(2), Notes: k.Notes})
	}
	return out, nil
}

func (s *service) SetKPI(ctx context.Context, userID int64, req SetKPIRequest) ([]KPIResponse, error) {
	seen := map[int64]bool{}
	rows := make([]RemunKPIScore, 0, len(req.Items))
	now := time.Now()
	for i, it := range req.Items {
		if seen[it.EmployeeID] {
			return nil, response.Unprocessable("Pegawai duplikat", map[string]string{fmt.Sprintf("items.%d.employee_id", i): "Duplikat"})
		}
		seen[it.EmployeeID] = true
		if it.Score.IsNegative() || it.Score.GreaterThan(hundred) {
			return nil, response.Unprocessable("Nilai KPI harus 0-100", map[string]string{fmt.Sprintf("items.%d.score", i): "Harus 0-100"})
		}
		if _, err := s.repo.GetEmployee(ctx, it.EmployeeID); err != nil {
			return nil, response.Unprocessable("Pegawai tidak ditemukan", map[string]string{fmt.Sprintf("items.%d.employee_id", i): "Tidak ditemukan"})
		}
		uid := userID
		rows = append(rows, RemunKPIScore{
			EmployeeID: it.EmployeeID, PeriodYear: int16(req.PeriodYear), PeriodMonth: int16(req.PeriodMonth),
			KPIScore: it.Score.Round(2), Notes: trimPtr(it.Notes), ScoredBy: &uid, UpdatedAt: now,
		})
	}
	if err := s.repo.UpsertKPI(ctx, rows); err != nil {
		return nil, err
	}
	return s.ListKPI(ctx, req.PeriodYear, req.PeriodMonth)
}

// SimulateRemun membagi dana jasa pelayanan berdasarkan poin x faktor KPI.
// Nilai per poin = dana / total poin terbobot. Sisa pembulatan rupiah diberikan ke penerima terbesar
// agar total yang dibagikan sama persis dengan dana.
func (s *service) SimulateRemun(ctx context.Context, req SimulateRemunRequest) (*SimulateRemunResponse, error) {
	if !req.PoolAmount.IsPositive() {
		return nil, response.Unprocessable("Dana jasa pelayanan wajib lebih dari 0", map[string]string{"pool_amount": "Wajib lebih dari 0"})
	}
	pool := req.PoolAmount.Round(2)
	asOf := time.Date(req.PeriodYear, time.Month(req.PeriodMonth), 1, 0, 0, 0, 0, time.Local).AddDate(0, 1, -1)
	rows, err := s.repo.PointsForPeriod(ctx, asOf, req.UnitID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, response.Unprocessable("Belum ada pegawai non-dokter dengan indeks poin pada periode ini", nil)
	}

	type calc struct {
		row      pointsRow
		factor   decimal.Decimal
		weighted decimal.Decimal
		amount   decimal.Decimal
	}
	items := make([]calc, 0, len(rows))
	totalPoints := decimal.Zero
	for _, r := range rows {
		factor := decimal.NewFromInt(1)
		if r.KPIScore != nil {
			factor = r.KPIScore.Div(hundred)
		}
		w := r.Points.Mul(factor).Round(4)
		totalPoints = totalPoints.Add(w)
		items = append(items, calc{row: r, factor: factor, weighted: w})
	}
	if !totalPoints.IsPositive() {
		return nil, response.Unprocessable("Total poin terbobot bernilai 0 (periksa nilai KPI)", nil)
	}
	pointValue := pool.Div(totalPoints)
	distributed := decimal.Zero
	largest := 0
	for i := range items {
		items[i].amount = items[i].weighted.Mul(pointValue).RoundFloor(2)
		distributed = distributed.Add(items[i].amount)
		if items[i].amount.GreaterThan(items[largest].amount) {
			largest = i
		}
	}
	if remainder := pool.Sub(distributed); !remainder.IsZero() {
		items[largest].amount = items[largest].amount.Add(remainder)
		distributed = pool
	}

	sort.Slice(items, func(i, j int) bool { return items[i].amount.GreaterThan(items[j].amount) })
	out := &SimulateRemunResponse{
		PoolAmount: pool.StringFixed(2), TotalPoints: totalPoints.StringFixed(4), PointValue: pointValue.Round(4).StringFixed(4),
		EmployeeCount: len(items), DistributedSum: distributed.StringFixed(2),
	}
	for _, it := range items {
		a := RemunAllocation{
			EmployeeID: it.row.EmployeeID, EmployeeNo: it.row.EmployeeNo, FullName: it.row.FullName, Profession: it.row.Profession,
			BasePoints: it.row.Points.StringFixed(2), KPIFactor: it.factor.StringFixed(4), WeightedPoints: it.weighted.StringFixed(4),
			Amount: it.amount.StringFixed(2),
		}
		if it.row.KPIScore != nil {
			k := it.row.KPIScore.StringFixed(2)
			a.KPIScore = &k
		}
		out.Allocations = append(out.Allocations, a)
	}
	return out, nil
}

// ================================================================ helper

func overlaps(aFrom time.Time, aTo *time.Time, bFrom time.Time, bTo *time.Time) bool {
	far := time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)
	ae, be := far, far
	if aTo != nil {
		ae = *aTo
	}
	if bTo != nil {
		be = *bTo
	}
	return !aFrom.After(be) && !bFrom.After(ae)
}

func toEmployeeBrief(e *Employee) *EmployeeBrief {
	if e == nil {
		return nil
	}
	name := e.FullName
	if e.FrontTitle != nil && *e.FrontTitle != "" {
		name = *e.FrontTitle + " " + name
	}
	if e.BackTitle != nil && *e.BackTitle != "" {
		name += ", " + *e.BackTitle
	}
	return &EmployeeBrief{ID: e.ID, EmployeeNo: e.EmployeeNo, FullName: e.FullName, DisplayName: name, EmployeeType: e.EmployeeType, Profession: e.Profession}
}

func toConfigResponse(c *DoctorSalaryConfig, today time.Time) SalaryConfigResponse {
	current := c.IsActive && !c.EffectiveFrom.After(today) && (c.EffectiveTo == nil || !c.EffectiveTo.Before(today))
	monthly := c.BaseSalary.Add(c.FunctionalAllowance)
	if c.SchemeType == "MITRA" && c.MinimumGuaranteeEnabled {
		monthly = c.MinimumGuarantee
	}
	return SalaryConfigResponse{
		ID: c.ID, Employee: toEmployeeBrief(c.Employee), SchemeType: c.SchemeType,
		BaseSalary: c.BaseSalary.StringFixed(2), FunctionalAllowance: c.FunctionalAllowance.StringFixed(2),
		DutyPayPerShift: c.DutyPayPerShift.StringFixed(2), OncallPayPerShift: c.OncallPayPerShift.StringFixed(2),
		MedicalFeeEnabled: c.MedicalFeeEnabled, FeeForServicePct: c.FeeForServicePct.StringFixed(2),
		MinimumGuarantee: c.MinimumGuarantee.StringFixed(2), MinimumGuaranteeEnabled: c.MinimumGuaranteeEnabled,
		TaxMethod: c.TaxMethod, EffectiveFrom: response.DateString(c.EffectiveFrom), EffectiveTo: response.DatePtr(c.EffectiveTo),
		IsActive: c.IsActive, IsCurrent: current, MonthlyFixed: monthly.StringFixed(2), UpdatedAt: c.UpdatedAt,
	}
}

func toFeeRuleResponse(x *DoctorFeeRule) FeeRuleResponse {
	r := FeeRuleResponse{
		ID: x.ID, Employee: toEmployeeBrief(x.Employee), RoleType: x.RoleType, ServiceGroup: x.ServiceGroup, PayerType: x.PayerType,
		SharePct: x.SharePct.StringFixed(3), ReleaseTrigger: x.ReleaseTrigger, EffectiveFrom: response.DateString(x.EffectiveFrom),
		EffectiveTo: response.DatePtr(x.EffectiveTo), IsActive: x.IsActive,
	}
	if x.FixedAmount != nil {
		v := x.FixedAmount.StringFixed(2)
		r.FixedAmount = &v
	}
	if x.Polyclinic != nil {
		r.Polyclinic = &RefItem{ID: x.Polyclinic.ID, Code: x.Polyclinic.Code, Name: x.Polyclinic.Name}
	}
	return r
}

func toIndexResponse(x *RemunIndex) RemunIndexResponse {
	return RemunIndexResponse{ID: x.ID, Category: x.Category, Code: x.Code, Name: x.Name, Points: x.Points.StringFixed(2), IsActive: x.IsActive}
}

func toEmployeeIndexResponse(x *EmployeeRemunIndex) EmployeeIndexResponse {
	r := EmployeeIndexResponse{ID: x.ID, IndexID: x.RemunIndexID, EffectiveFrom: response.DateString(x.EffectiveFrom), EffectiveTo: response.DatePtr(x.EffectiveTo)}
	if x.Index != nil {
		r.Category, r.Code, r.Name, r.Points = x.Index.Category, x.Index.Code, x.Index.Name, x.Index.Points.StringFixed(2)
	}
	return r
}

func uniqueIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

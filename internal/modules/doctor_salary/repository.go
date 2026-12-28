package doctor_salary

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul doctor_salary.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	ListConfigs(ctx context.Context, q SalaryConfigQuery) ([]DoctorSalaryConfig, int64, error)
	GetConfig(ctx context.Context, id int64) (*DoctorSalaryConfig, error)
	LockConfigsForEmployee(ctx context.Context, employeeID int64) ([]DoctorSalaryConfig, error)
	ActiveConfig(ctx context.Context, employeeID int64, on time.Time) (*DoctorSalaryConfig, error)
	CreateConfig(ctx context.Context, c *DoctorSalaryConfig) error
	SaveConfig(ctx context.Context, c *DoctorSalaryConfig) error
	CloseConfig(ctx context.Context, id int64, to time.Time) error
	SoftDeleteConfig(ctx context.Context, id int64) error

	GetEmployee(ctx context.Context, id int64) (*Employee, error)
	IsDoctor(ctx context.Context, employeeID int64) (bool, error)
	CountRosterShifts(ctx context.Context, employeeID int64, from, to time.Time) (duty int, oncall int, err error)
	PolyclinicExists(ctx context.Context, id int64) (bool, error)
	TariffGroupExists(ctx context.Context, code string) (bool, error)

	ListFeeRules(ctx context.Context, q FeeRuleQuery) ([]DoctorFeeRule, int64, error)
	GetFeeRule(ctx context.Context, id int64) (*DoctorFeeRule, error)
	DuplicateFeeRule(ctx context.Context, r *DoctorFeeRule) (bool, error)
	CreateFeeRule(ctx context.Context, r *DoctorFeeRule) error
	SaveFeeRule(ctx context.Context, r *DoctorFeeRule) error
	SoftDeleteFeeRule(ctx context.Context, id int64) error

	ListIndices(ctx context.Context, category string, activeOnly bool) ([]RemunIndex, error)
	IndexUsage(ctx context.Context) (map[int64]int64, error)
	GetIndex(ctx context.Context, id int64) (*RemunIndex, error)
	GetIndices(ctx context.Context, ids []int64) ([]RemunIndex, error)
	IndexCodeExists(ctx context.Context, category, code string, exceptID int64) (bool, error)
	CreateIndex(ctx context.Context, x *RemunIndex) error
	SaveIndex(ctx context.Context, x *RemunIndex) error
	DeleteIndex(ctx context.Context, id int64) error

	EmployeeIndices(ctx context.Context, employeeID int64, activeOn *time.Time) ([]EmployeeRemunIndex, error)
	ReplaceEmployeeIndices(ctx context.Context, employeeID int64, from time.Time, indexIDs []int64) error
	PointsSummary(ctx context.Context, q RemunPointsQuery) ([]RemunPointsRow, int64, error)
	PointsForPeriod(ctx context.Context, asOf time.Time, unitID *int64) ([]pointsRow, error)

	ListKPI(ctx context.Context, year, month int) ([]RemunKPIScore, error)
	UpsertKPI(ctx context.Context, rows []RemunKPIScore) error
}

type pointsRow struct {
	EmployeeID int64
	EmployeeNo string
	FullName   string
	Profession string
	Points     decimal.Decimal
	KPIScore   *decimal.Decimal
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func ymd(t time.Time) string { return t.Format("2006-01-02") }

// Pegawai non-dokter = tidak memiliki profil dokter aktif.
const nonDoctorFilter = "NOT EXISTS (SELECT 1 FROM doctors d WHERE d.employee_id = e.id AND d.deleted_at IS NULL)"

// ---------------------------------------------------------------- Konfigurasi gaji

var configSort = map[string]string{
	"full_name": "e.full_name", "scheme_type": "doctor_salary_configs.scheme_type",
	"effective_from": "doctor_salary_configs.effective_from", "base_salary": "doctor_salary_configs.base_salary",
}

func (r *repository) ListConfigs(ctx context.Context, q SalaryConfigQuery) ([]DoctorSalaryConfig, int64, error) {
	tx := r.db.WithContext(ctx).Model(&DoctorSalaryConfig{}).
		Joins("JOIN employees e ON e.id = doctor_salary_configs.employee_id AND e.deleted_at IS NULL")
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(e.full_name) LIKE ? OR lower(e.employee_no) LIKE ?", like, like)
	}
	if q.SchemeType != "" {
		tx = tx.Where("doctor_salary_configs.scheme_type = ?", q.SchemeType)
	}
	if q.EmployeeID > 0 {
		tx = tx.Where("doctor_salary_configs.employee_id = ?", q.EmployeeID)
	}
	if q.ActiveOnly {
		tx = tx.Where("doctor_salary_configs.is_active AND doctor_salary_configs.effective_from <= CURRENT_DATE AND (doctor_salary_configs.effective_to IS NULL OR doctor_salary_configs.effective_to >= CURRENT_DATE)")
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []DoctorSalaryConfig
	err := tx.Preload("Employee").
		Order(response.OrderBy(q.SortBy, q.SortDir, configSort, "e.full_name ASC, doctor_salary_configs.effective_from DESC")).
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetConfig(ctx context.Context, id int64) (*DoctorSalaryConfig, error) {
	var c DoctorSalaryConfig
	if err := r.db.WithContext(ctx).Preload("Employee").First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) LockConfigsForEmployee(ctx context.Context, employeeID int64) ([]DoctorSalaryConfig, error) {
	var rows []DoctorSalaryConfig
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("employee_id = ?", employeeID).Order("effective_from").Find(&rows).Error
	return rows, err
}

func (r *repository) ActiveConfig(ctx context.Context, employeeID int64, on time.Time) (*DoctorSalaryConfig, error) {
	var c DoctorSalaryConfig
	err := r.db.WithContext(ctx).Preload("Employee").
		Where("employee_id = ? AND is_active AND effective_from <= ? AND (effective_to IS NULL OR effective_to >= ?)", employeeID, ymd(on), ymd(on)).
		Order("effective_from DESC").First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) CreateConfig(ctx context.Context, c *DoctorSalaryConfig) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(c).Error
}

func (r *repository) SaveConfig(ctx context.Context, c *DoctorSalaryConfig) error {
	return r.db.WithContext(ctx).Omit(clause.Associations, "created_at").Save(c).Error
}

func (r *repository) CloseConfig(ctx context.Context, id int64, to time.Time) error {
	return r.db.WithContext(ctx).Model(&DoctorSalaryConfig{}).Where("id = ?", id).Update("effective_to", ymd(to)).Error
}

func (r *repository) SoftDeleteConfig(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&DoctorSalaryConfig{}, id).Error
}

func (r *repository) GetEmployee(ctx context.Context, id int64) (*Employee, error) {
	var e Employee
	if err := r.db.WithContext(ctx).First(&e, id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *repository) IsDoctor(ctx context.Context, employeeID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("doctors").Where("employee_id = ? AND deleted_at IS NULL", employeeID).Count(&n).Error
	return n > 0, err
}

// CountRosterShifts menghitung shift jaga (PAGI/SIANG/MALAM/LONG_SHIFT) dan ON_CALL yang dihadiri pada rentang tanggal.
func (r *repository) CountRosterShifts(ctx context.Context, employeeID int64, from, to time.Time) (int, int, error) {
	var res struct {
		Duty   int
		Oncall int
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FILTER (WHERE p.shift_type IN ('PAGI','SIANG','MALAM','LONG_SHIFT')) AS duty,
		       COUNT(*) FILTER (WHERE p.shift_type = 'ON_CALL') AS oncall
		FROM employee_shifts s JOIN shift_patterns p ON p.id = s.shift_pattern_id
		WHERE s.employee_id = ? AND s.deleted_at IS NULL AND s.status = 'HADIR' AND s.shift_date BETWEEN ? AND ?`,
		employeeID, ymd(from), ymd(to)).Scan(&res).Error
	return res.Duty, res.Oncall, err
}

func (r *repository) PolyclinicExists(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("polyclinics").Where("id = ? AND deleted_at IS NULL", id).Count(&n).Error
	return n > 0, err
}

func (r *repository) TariffGroupExists(ctx context.Context, code string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("tariff_groups").Where("code = ? AND deleted_at IS NULL", code).Count(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------- Aturan jasa medis

func (r *repository) ListFeeRules(ctx context.Context, q FeeRuleQuery) ([]DoctorFeeRule, int64, error) {
	tx := r.db.WithContext(ctx).Model(&DoctorFeeRule{})
	if q.EmployeeID > 0 {
		tx = tx.Where("employee_id = ?", q.EmployeeID)
	}
	if q.RoleType != "" {
		tx = tx.Where("role_type = ?", q.RoleType)
	}
	if q.ActiveOnly {
		tx = tx.Where("is_active AND (effective_to IS NULL OR effective_to >= CURRENT_DATE)")
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []DoctorFeeRule
	err := tx.Preload("Employee").Preload("Polyclinic").
		Order("employee_id NULLS FIRST, role_type, service_group, payer_type, effective_from DESC").
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetFeeRule(ctx context.Context, id int64) (*DoctorFeeRule, error) {
	var x DoctorFeeRule
	if err := r.db.WithContext(ctx).Preload("Employee").Preload("Polyclinic").First(&x, id).Error; err != nil {
		return nil, err
	}
	return &x, nil
}

// DuplicateFeeRule: aturan aktif dengan kunci sama dan periode beririsan.
func (r *repository) DuplicateFeeRule(ctx context.Context, x *DoctorFeeRule) (bool, error) {
	to := "9999-12-31"
	if x.EffectiveTo != nil {
		to = ymd(*x.EffectiveTo)
	}
	var n int64
	err := r.db.WithContext(ctx).Model(&DoctorFeeRule{}).
		Where("id <> ? AND is_active AND role_type = ? AND service_group = ? AND payer_type = ?", x.ID, x.RoleType, x.ServiceGroup, x.PayerType).
		Where("employee_id IS NOT DISTINCT FROM ? AND polyclinic_id IS NOT DISTINCT FROM ?", x.EmployeeID, x.PolyclinicID).
		Where("effective_from <= ? AND COALESCE(effective_to, '9999-12-31') >= ?", to, ymd(x.EffectiveFrom)).
		Count(&n).Error
	return n > 0, err
}

func (r *repository) CreateFeeRule(ctx context.Context, x *DoctorFeeRule) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(x).Error
}

func (r *repository) SaveFeeRule(ctx context.Context, x *DoctorFeeRule) error {
	return r.db.WithContext(ctx).Omit(clause.Associations, "created_at").Save(x).Error
}

func (r *repository) SoftDeleteFeeRule(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&DoctorFeeRule{}, id).Error
}

// ---------------------------------------------------------------- Indeks remunerasi

func (r *repository) ListIndices(ctx context.Context, category string, activeOnly bool) ([]RemunIndex, error) {
	tx := r.db.WithContext(ctx)
	if category != "" {
		tx = tx.Where("category = ?", category)
	}
	if activeOnly {
		tx = tx.Where("is_active")
	}
	var rows []RemunIndex
	err := tx.Order("category, points DESC, code").Find(&rows).Error
	return rows, err
}

func (r *repository) IndexUsage(ctx context.Context) (map[int64]int64, error) {
	type row struct {
		RemunIndexID int64
		N            int64
	}
	var rows []row
	err := r.db.WithContext(ctx).Model(&EmployeeRemunIndex{}).Select("remun_index_id, count(*) AS n").
		Where("effective_to IS NULL OR effective_to >= CURRENT_DATE").Group("remun_index_id").Scan(&rows).Error
	out := map[int64]int64{}
	for _, x := range rows {
		out[x.RemunIndexID] = x.N
	}
	return out, err
}

func (r *repository) GetIndex(ctx context.Context, id int64) (*RemunIndex, error) {
	var x RemunIndex
	if err := r.db.WithContext(ctx).First(&x, id).Error; err != nil {
		return nil, err
	}
	return &x, nil
}

func (r *repository) GetIndices(ctx context.Context, ids []int64) ([]RemunIndex, error) {
	var rows []RemunIndex
	if len(ids) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&rows).Error
	return rows, err
}

func (r *repository) IndexCodeExists(ctx context.Context, category, code string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&RemunIndex{}).Where("category = ? AND code = ? AND id <> ?", category, code, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CreateIndex(ctx context.Context, x *RemunIndex) error {
	return r.db.WithContext(ctx).Create(x).Error
}

func (r *repository) SaveIndex(ctx context.Context, x *RemunIndex) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(x).Error
}

func (r *repository) DeleteIndex(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&RemunIndex{}, id).Error
}

func (r *repository) EmployeeIndices(ctx context.Context, employeeID int64, activeOn *time.Time) ([]EmployeeRemunIndex, error) {
	tx := r.db.WithContext(ctx).Preload("Index").Where("employee_id = ?", employeeID)
	if activeOn != nil {
		tx = tx.Where("effective_from <= ? AND (effective_to IS NULL OR effective_to >= ?)", ymd(*activeOn), ymd(*activeOn))
	}
	var rows []EmployeeRemunIndex
	err := tx.Order("effective_from DESC, id").Find(&rows).Error
	return rows, err
}

// ReplaceEmployeeIndices menutup indeks yang berlaku pada tanggal `from` (effective_to = from - 1),
// menghapus penetapan yang dimulai pada/sesudah `from`, lalu menyisipkan indeks baru.
func (r *repository) ReplaceEmployeeIndices(ctx context.Context, employeeID int64, from time.Time, indexIDs []int64) error {
	db := r.db.WithContext(ctx)
	if err := db.Where("employee_id = ? AND effective_from >= ?", employeeID, ymd(from)).Delete(&EmployeeRemunIndex{}).Error; err != nil {
		return err
	}
	if err := db.Model(&EmployeeRemunIndex{}).
		Where("employee_id = ? AND effective_from < ? AND (effective_to IS NULL OR effective_to >= ?)", employeeID, ymd(from), ymd(from)).
		Update("effective_to", ymd(from.AddDate(0, 0, -1))).Error; err != nil {
		return err
	}
	if len(indexIDs) == 0 {
		return nil
	}
	rows := make([]EmployeeRemunIndex, 0, len(indexIDs))
	for _, id := range indexIDs {
		rows = append(rows, EmployeeRemunIndex{EmployeeID: employeeID, RemunIndexID: id, EffectiveFrom: from})
	}
	return db.Omit(clause.Associations).Create(&rows).Error
}

func (r *repository) PointsSummary(ctx context.Context, q RemunPointsQuery) ([]RemunPointsRow, int64, error) {
	where := "e.deleted_at IS NULL AND e.status = 'AKTIF' AND " + nonDoctorFilter
	args := []any{}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		where += " AND (lower(e.full_name) LIKE ? OR lower(e.employee_no) LIKE ?)"
		args = append(args, like, like)
	}
	if q.UnitID > 0 {
		where += " AND e.unit_id = ?"
		args = append(args, q.UnitID)
	}
	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT count(*) FROM employees e WHERE "+where, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	asOf := ymd(q.AsOf)
	sql := `
		SELECT e.id AS employee_id, e.employee_no, e.full_name, e.profession, u.name AS unit_name,
		       COALESCE(SUM(ri.points), 0)::text AS total_points, COUNT(ri.id) AS index_count,
		       COALESCE(string_agg(ri.category || ':' || ri.code || '=' || ri.points::text, ', ' ORDER BY ri.category), '') AS breakdown
		FROM employees e
		LEFT JOIN units u ON u.id = e.unit_id
		LEFT JOIN employee_remun_indices eri ON eri.employee_id = e.id
		      AND eri.effective_from <= ? AND (eri.effective_to IS NULL OR eri.effective_to >= ?)
		LEFT JOIN remun_indices ri ON ri.id = eri.remun_index_id
		WHERE ` + where + `
		GROUP BY e.id, e.employee_no, e.full_name, e.profession, u.name
		ORDER BY e.full_name
		LIMIT ? OFFSET ?`
	full := append([]any{asOf, asOf}, args...)
	full = append(full, q.PerPage, (q.Page-1)*q.PerPage)
	var rows []RemunPointsRow
	err := r.db.WithContext(ctx).Raw(sql, full...).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) PointsForPeriod(ctx context.Context, asOf time.Time, unitID *int64) ([]pointsRow, error) {
	where := "e.deleted_at IS NULL AND e.status IN ('AKTIF','CUTI') AND " + nonDoctorFilter
	args := []any{ymd(asOf), ymd(asOf), int(asOf.Year()), int(asOf.Month())}
	if unitID != nil {
		where += " AND e.unit_id = ?"
		args = append(args, *unitID)
	}
	type raw struct {
		EmployeeID int64
		EmployeeNo string
		FullName   string
		Profession string
		Points     string
		KPIScore   *string
	}
	var rows []raw
	err := r.db.WithContext(ctx).Raw(`
		SELECT e.id AS employee_id, e.employee_no, e.full_name, e.profession,
		       COALESCE(SUM(ri.points), 0)::text AS points, MAX(k.kpi_score)::text AS kpi_score
		FROM employees e
		JOIN employee_remun_indices eri ON eri.employee_id = e.id
		     AND eri.effective_from <= ? AND (eri.effective_to IS NULL OR eri.effective_to >= ?)
		JOIN remun_indices ri ON ri.id = eri.remun_index_id AND ri.is_active
		LEFT JOIN remun_kpi_scores k ON k.employee_id = e.id AND k.period_year = ? AND k.period_month = ?
		WHERE `+where+`
		GROUP BY e.id, e.employee_no, e.full_name, e.profession
		HAVING COALESCE(SUM(ri.points), 0) > 0
		ORDER BY e.id`, args...).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]pointsRow, 0, len(rows))
	for _, x := range rows {
		p, err := decimal.NewFromString(x.Points)
		if err != nil {
			return nil, err
		}
		pr := pointsRow{EmployeeID: x.EmployeeID, EmployeeNo: x.EmployeeNo, FullName: x.FullName, Profession: x.Profession, Points: p}
		if x.KPIScore != nil {
			k, err := decimal.NewFromString(*x.KPIScore)
			if err != nil {
				return nil, err
			}
			pr.KPIScore = &k
		}
		out = append(out, pr)
	}
	return out, nil
}

func (r *repository) ListKPI(ctx context.Context, year, month int) ([]RemunKPIScore, error) {
	var rows []RemunKPIScore
	err := r.db.WithContext(ctx).Where("period_year = ? AND period_month = ?", year, month).Order("employee_id").Find(&rows).Error
	return rows, err
}

func (r *repository) UpsertKPI(ctx context.Context, rows []RemunKPIScore) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "employee_id"}, {Name: "period_year"}, {Name: "period_month"}},
		DoUpdates: clause.AssignmentColumns([]string{"kpi_score", "notes", "scored_by", "updated_at"}),
	}).Create(&rows).Error
}

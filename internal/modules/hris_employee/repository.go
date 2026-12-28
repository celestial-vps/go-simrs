package hris_employee

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul hris_employee.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	ListEmployees(ctx context.Context, q ListEmployeesQuery) ([]Employee, int64, error)
	GetEmployee(ctx context.Context, id int64, lock bool) (*Employee, error)
	EmployeeNoExists(ctx context.Context, no string, exceptID int64) (bool, error)
	NIKExists(ctx context.Context, nik string, exceptID int64) (bool, error)
	CreateEmployee(ctx context.Context, e *Employee) error
	SaveEmployee(ctx context.Context, e *Employee) error
	SoftDeleteEmployee(ctx context.Context, id int64) error

	GetDoctorByEmployee(ctx context.Context, employeeID int64, unscoped bool) (*Doctor, error)
	CreateDoctor(ctx context.Context, d *Doctor) error
	SaveDoctor(ctx context.Context, d *Doctor) error
	SoftDeleteDoctorByEmployee(ctx context.Context, employeeID int64) error
	DeactivateDoctorSchedules(ctx context.Context, employeeID int64, reason string) (int64, error)

	ListCredentials(ctx context.Context, employeeID int64) ([]Credential, error)
	GetCredential(ctx context.Context, id int64) (*Credential, error)
	CreateCredential(ctx context.Context, c *Credential) error
	SaveCredential(ctx context.Context, c *Credential) error
	SoftDeleteCredential(ctx context.Context, id int64) error
	CanPractice(ctx context.Context, employeeID int64, on time.Time) (bool, error)
	ListExpiring(ctx context.Context, q ExpiryQuery) ([]Credential, int64, error)
	ExpirySummary(ctx context.Context) (*ExpirySummary, error)
	RunExpiryBlock(ctx context.Context) (int, error)
	CountExpiredMarked(ctx context.Context) (int64, error)

	UnitExists(ctx context.Context, id int64) (bool, error)
	DepartmentExists(ctx context.Context, id int64) (bool, error)
	PolyclinicExists(ctx context.Context, id int64) (bool, error)
	ListUnits(ctx context.Context) ([]Unit, error)
	ListDepartments(ctx context.Context) ([]Department, error)
	ListPolyclinics(ctx context.Context, search string) ([]Polyclinic, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

var employeeSort = map[string]string{
	"employee_no": "employees.employee_no", "full_name": "employees.full_name", "employee_type": "employees.employee_type",
	"profession": "employees.profession", "status": "employees.status", "join_date": "employees.join_date", "created_at": "employees.created_at",
}

func (r *repository) ListEmployees(ctx context.Context, q ListEmployeesQuery) ([]Employee, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Employee{})
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(employees.full_name) LIKE ? OR lower(employees.employee_no) LIKE ? OR employees.nik LIKE ? OR lower(coalesce(employees.specialization,'')) LIKE ?",
			like, like, like, like)
	}
	if q.EmployeeType != "" {
		tx = tx.Where("employees.employee_type = ?", q.EmployeeType)
	}
	if q.Profession != "" {
		tx = tx.Where("employees.profession = ?", q.Profession)
	}
	if q.Status != "" {
		tx = tx.Where("employees.status = ?", q.Status)
	}
	if q.UnitID > 0 {
		tx = tx.Where("employees.unit_id = ?", q.UnitID)
	}
	if q.DepartmentID > 0 {
		tx = tx.Where("employees.department_id = ?", q.DepartmentID)
	}
	if q.DoctorsOnly {
		tx = tx.Where("EXISTS (SELECT 1 FROM doctors d WHERE d.employee_id = employees.id AND d.deleted_at IS NULL)")
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Employee
	err := tx.Preload("Unit").Preload("Department").Preload("Doctor").Preload("Doctor.MainPolyclinic").
		Order(response.OrderBy(q.SortBy, q.SortDir, employeeSort, "employees.full_name ASC")).
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetEmployee(ctx context.Context, id int64, lock bool) (*Employee, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
		var e Employee
		if err := tx.First(&e, id).Error; err != nil {
			return nil, err
		}
		return &e, nil
	}
	var e Employee
	err := tx.Preload("Unit").Preload("Department").Preload("Doctor").Preload("Doctor.MainPolyclinic").First(&e, id).Error
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *repository) EmployeeNoExists(ctx context.Context, no string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Employee{}).Where("employee_no = ? AND id <> ?", no, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) NIKExists(ctx context.Context, nik string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Employee{}).Where("nik = ? AND id <> ?", nik, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CreateEmployee(ctx context.Context, e *Employee) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(e).Error
}

func (r *repository) SaveEmployee(ctx context.Context, e *Employee) error {
	return r.db.WithContext(ctx).Omit(clause.Associations, "created_at").Save(e).Error
}

func (r *repository) SoftDeleteEmployee(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Employee{}, id).Error
}

func (r *repository) GetDoctorByEmployee(ctx context.Context, employeeID int64, unscoped bool) (*Doctor, error) {
	tx := r.db.WithContext(ctx)
	if unscoped {
		tx = tx.Unscoped()
	}
	var d Doctor
	if err := tx.Where("employee_id = ?", employeeID).Order("id DESC").First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *repository) CreateDoctor(ctx context.Context, d *Doctor) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(d).Error
}

func (r *repository) SaveDoctor(ctx context.Context, d *Doctor) error {
	return r.db.WithContext(ctx).Unscoped().Omit(clause.Associations, "created_at").Save(d).Error
}

func (r *repository) SoftDeleteDoctorByEmployee(ctx context.Context, employeeID int64) error {
	return r.db.WithContext(ctx).Where("employee_id = ?", employeeID).Delete(&Doctor{}).Error
}

func (r *repository) DeactivateDoctorSchedules(ctx context.Context, employeeID int64, reason string) (int64, error) {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE doctor_schedules ds SET is_active = FALSE, blocked_reason = ?
		FROM doctors d WHERE d.id = ds.doctor_id AND d.employee_id = ? AND ds.is_active AND ds.deleted_at IS NULL`, reason, employeeID)
	return res.RowsAffected, res.Error
}

func (r *repository) ListCredentials(ctx context.Context, employeeID int64) ([]Credential, error) {
	var rows []Credential
	err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).
		Order("credential_type, expiry_date NULLS LAST, id").Find(&rows).Error
	return rows, err
}

func (r *repository) GetCredential(ctx context.Context, id int64) (*Credential, error) {
	var c Credential
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) CreateCredential(ctx context.Context, c *Credential) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(c).Error
}

func (r *repository) SaveCredential(ctx context.Context, c *Credential) error {
	return r.db.WithContext(ctx).Omit(clause.Associations, "created_at").Save(c).Error
}

func (r *repository) SoftDeleteCredential(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Credential{}, id).Error
}

func (r *repository) CanPractice(ctx context.Context, employeeID int64, on time.Time) (bool, error) {
	var ok bool
	err := r.db.WithContext(ctx).Raw("SELECT fn_employee_can_practice(?, ?::date)", employeeID, on.Format("2006-01-02")).Scan(&ok).Error
	return ok, err
}

func (r *repository) ListExpiring(ctx context.Context, q ExpiryQuery) ([]Credential, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Credential{}).
		Joins("JOIN employees e ON e.id = employee_credentials.employee_id AND e.deleted_at IS NULL AND e.status IN ('AKTIF','CUTI')").
		Where("employee_credentials.expiry_date IS NOT NULL AND employee_credentials.status <> 'DICABUT'").
		Where("employee_credentials.expiry_date <= CURRENT_DATE + make_interval(days => ?)", q.WithinDays)
	if !q.IncludeExpired {
		tx = tx.Where("employee_credentials.expiry_date >= CURRENT_DATE")
	}
	if q.CredentialType != "" {
		tx = tx.Where("employee_credentials.credential_type = ?", q.CredentialType)
	}
	if q.UnitID > 0 {
		tx = tx.Where("e.unit_id = ?", q.UnitID)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Credential
	err := tx.Preload("Employee").Order("employee_credentials.expiry_date ASC, employee_credentials.id").
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) ExpirySummary(ctx context.Context) (*ExpirySummary, error) {
	var s ExpirySummary
	err := r.db.WithContext(ctx).Raw(`
		SELECT
		  COUNT(*) FILTER (WHERE c.expiry_date < CURRENT_DATE)                                          AS expired,
		  COUNT(*) FILTER (WHERE c.expiry_date >= CURRENT_DATE AND c.expiry_date <= CURRENT_DATE + 30)  AS within30,
		  COUNT(*) FILTER (WHERE c.expiry_date >= CURRENT_DATE AND c.expiry_date <= CURRENT_DATE + 90)  AS within90,
		  COUNT(*) FILTER (WHERE c.expiry_date >= CURRENT_DATE AND c.expiry_date <= CURRENT_DATE + 180) AS within180
		FROM employee_credentials c
		JOIN employees e ON e.id = c.employee_id AND e.deleted_at IS NULL AND e.status IN ('AKTIF','CUTI')
		WHERE c.deleted_at IS NULL AND c.expiry_date IS NOT NULL AND c.status <> 'DICABUT'`).
		Row().Scan(&s.Expired, &s.Within30, &s.Within90, &s.Within180)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) RunExpiryBlock(ctx context.Context) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Raw("SELECT fn_block_expired_doctor_schedules()").Scan(&n).Error
	return n, err
}

func (r *repository) CountExpiredMarked(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Credential{}).Where("status = 'KEDALUWARSA'").Count(&n).Error
	return n, err
}

func (r *repository) exists(ctx context.Context, table string, id int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table(table).Where("id = ? AND deleted_at IS NULL", id).Count(&n).Error
	return n > 0, err
}

func (r *repository) UnitExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, "units", id)
}
func (r *repository) DepartmentExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, "departments", id)
}
func (r *repository) PolyclinicExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, "polyclinics", id)
}

func (r *repository) ListUnits(ctx context.Context) ([]Unit, error) {
	var rows []Unit
	err := r.db.WithContext(ctx).Where("deleted_at IS NULL AND is_active").Order("name").Find(&rows).Error
	return rows, err
}

func (r *repository) ListDepartments(ctx context.Context) ([]Department, error) {
	var rows []Department
	err := r.db.WithContext(ctx).Where("deleted_at IS NULL AND is_active").Order("dept_type, name").Find(&rows).Error
	return rows, err
}

func (r *repository) ListPolyclinics(ctx context.Context, search string) ([]Polyclinic, error) {
	tx := r.db.WithContext(ctx).Where("deleted_at IS NULL AND is_active")
	if search != "" {
		tx = tx.Where("lower(name) LIKE ? OR lower(code) LIKE ?", response.LikePattern(search), response.LikePattern(search))
	}
	var rows []Polyclinic
	err := tx.Order("name").Limit(100).Find(&rows).Error
	return rows, err
}

package nutrition

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul nutrition.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	DietTypes(ctx context.Context) ([]DietType, error)
	GetDietType(ctx context.Context, id int64) (*DietType, error)
	Wards(ctx context.Context) ([]WardRow, error)
	Patients(ctx context.Context, wardID int64, search string, registrationID int64) ([]PatientRow, error)
	ActiveAdmission(ctx context.Context, registrationID int64) (*int64, error)
	ActiveOrders(ctx context.Context, registrationID int64) ([]DietOrder, error)
	History(ctx context.Context, registrationID int64) ([]DietOrderRow, error)
	GetOrder(ctx context.Context, id int64, lock bool) (*DietOrder, error)
	SaveOrder(ctx context.Context, o *DietOrder) error
	CancelFutureMeals(ctx context.Context, orderID int64, from time.Time) error
	OrdersForDate(ctx context.Context, date time.Time) ([]orderForDate, error)
	InsertMeal(ctx context.Context, m *Meal) (bool, error)
	Meals(ctx context.Context, q MealQuery) ([]MealRow, error)
	GetMeal(ctx context.Context, id int64, lock bool) (*Meal, error)
	SaveMeal(ctx context.Context, m *Meal) error
}

type orderForDate struct {
	ID       int64
	Texture  string
	DietName string
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func (r *repository) DietTypes(ctx context.Context) ([]DietType, error) {
	var rows []DietType
	err := r.db.WithContext(ctx).Where("is_active").Order("name").Find(&rows).Error
	return rows, err
}

func (r *repository) GetDietType(ctx context.Context, id int64) (*DietType, error) {
	var d DietType
	if err := r.db.WithContext(ctx).Where("is_active").First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

const inpatientJoins = `JOIN bed_assignments ba ON ba.admission_id = ad.id AND ba.end_at IS NULL
	JOIN beds b ON b.id = ba.bed_id JOIN wards w ON w.id = b.ward_id`

func (r *repository) Wards(ctx context.Context) ([]WardRow, error) {
	var rows []WardRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT w.id, w.code, w.name, w.ward_class, count(ad.id) AS patients,
		       count(ad.id) FILTER (WHERE EXISTS (SELECT 1 FROM patient_diet_orders o WHERE o.registration_id = ad.registration_id AND o.status = 'AKTIF')) AS with_diet,
		       count(ad.id) FILTER (WHERE NOT EXISTS (SELECT 1 FROM patient_diet_orders o WHERE o.registration_id = ad.registration_id AND o.status = 'AKTIF')) AS without_diet
		FROM admissions ad ` + inpatientJoins + `
		WHERE ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG')
		GROUP BY w.id ORDER BY w.name`).Scan(&rows).Error
	return rows, err
}

func (r *repository) Patients(ctx context.Context, wardID int64, search string, registrationID int64) ([]PatientRow, error) {
	tx := r.db.WithContext(ctx).Table("admissions ad").
		Select(`ad.registration_id, ad.id AS admission_id, ad.admission_no, p.id AS patient_id, p.medical_record_no, p.full_name AS patient_name,
			p.gender, p.birth_date, p.allergy_summary, w.id AS ward_id, w.name AS ward_name, b.bed_code,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS dpjp_name, ad.diagnosis_on_admit, ad.admitted_at,
			o.id AS diet_order_id, o.diet_type_id, dt.code AS diet_code, dt.name AS diet_name, o.texture, o.food_allergies,
			o.start_date AS diet_start_date, o.end_date AS diet_end_date, eo.full_name AS ordered_by_name`).
		Joins("JOIN patients p ON p.id = ad.patient_id").
		Joins(inpatientJoins).
		Joins("LEFT JOIN doctors d ON d.id = ad.dpjp_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Joins(`LEFT JOIN LATERAL (SELECT * FROM patient_diet_orders x WHERE x.registration_id = ad.registration_id AND x.status = 'AKTIF'
			ORDER BY x.start_date DESC, x.id DESC LIMIT 1) o ON TRUE`).
		Joins("LEFT JOIN diet_types dt ON dt.id = o.diet_type_id").
		Joins("LEFT JOIN employees eo ON eo.id = o.ordered_by").
		Where("ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG')")
	if registrationID > 0 {
		tx = tx.Where("ad.registration_id = ?", registrationID)
	}
	if wardID > 0 {
		tx = tx.Where("w.id = ?", wardID)
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(b.bed_code) LIKE ?", like, like, like)
	}
	var rows []PatientRow
	err := tx.Order("w.name, b.bed_code").Limit(500).Scan(&rows).Error
	return rows, err
}

func (r *repository) ActiveAdmission(ctx context.Context, registrationID int64) (*int64, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Raw(`SELECT id FROM admissions WHERE registration_id = ? AND deleted_at IS NULL
		AND status IN ('DIRAWAT','PERSIAPAN_PULANG') ORDER BY id DESC LIMIT 1`, registrationID).Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return &ids[0], nil
}

func (r *repository) ActiveOrders(ctx context.Context, registrationID int64) ([]DietOrder, error) {
	var rows []DietOrder
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("registration_id = ? AND status = 'AKTIF'", registrationID).Find(&rows).Error
	return rows, err
}

func (r *repository) History(ctx context.Context, registrationID int64) ([]DietOrderRow, error) {
	var rows []DietOrderRow
	err := r.db.WithContext(ctx).Table("patient_diet_orders o").
		Select(`o.id, o.diet_type_id, dt.code AS diet_code, dt.name AS diet_name, o.texture, o.food_allergies, o.start_date, o.end_date,
			o.status, e.full_name AS ordered_by_name, o.created_at`).
		Joins("JOIN diet_types dt ON dt.id = o.diet_type_id").
		Joins("LEFT JOIN employees e ON e.id = o.ordered_by").
		Where("o.registration_id = ?", registrationID).Order("o.created_at DESC").Scan(&rows).Error
	return rows, err
}

func (r *repository) GetOrder(ctx context.Context, id int64, lock bool) (*DietOrder, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var o DietOrder
	if err := tx.First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *repository) SaveOrder(ctx context.Context, o *DietOrder) error {
	if o.ID == 0 {
		return r.db.WithContext(ctx).Create(o).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(o).Error
}

// CancelFutureMeals menghapus jadwal saji yang belum diproses dapur mulai tanggal tertentu (order diganti/dihentikan).
func (r *repository) CancelFutureMeals(ctx context.Context, orderID int64, from time.Time) error {
	return r.db.WithContext(ctx).Where("diet_order_id = ? AND service_date >= ? AND status = 'DIJADWALKAN'", orderID, from.Format("2006-01-02")).
		Delete(&Meal{}).Error
}

func (r *repository) OrdersForDate(ctx context.Context, date time.Time) ([]orderForDate, error) {
	var rows []orderForDate
	d := date.Format("2006-01-02")
	err := r.db.WithContext(ctx).Raw(`
		SELECT o.id, o.texture, dt.name AS diet_name
		FROM patient_diet_orders o
		JOIN diet_types dt ON dt.id = o.diet_type_id
		JOIN admissions ad ON ad.registration_id = o.registration_id AND ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG')
		WHERE o.status = 'AKTIF' AND o.start_date <= ?::date AND (o.end_date IS NULL OR o.end_date >= ?::date)
		ORDER BY o.id`, d, d).Scan(&rows).Error
	return rows, err
}

// InsertMeal membuat jadwal saji; false bila sudah ada (UNIQUE diet_order_id, service_date, meal_time).
func (r *repository) InsertMeal(ctx context.Context, m *Meal) (bool, error) {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(m)
	return res.RowsAffected > 0, res.Error
}

func (r *repository) Meals(ctx context.Context, q MealQuery) ([]MealRow, error) {
	tx := r.db.WithContext(ctx).Table("meal_services m").
		Select(`m.id, m.diet_order_id, m.service_date, m.meal_time, m.menu_text, m.portion_eaten_pct, m.status, e.full_name AS delivered_by_name,
			m.delivered_at, o.registration_id, p.medical_record_no, p.full_name AS patient_name, w.name AS ward_name, b.bed_code,
			dt.code AS diet_code, dt.name AS diet_name, o.texture, o.food_allergies`).
		Joins("JOIN patient_diet_orders o ON o.id = m.diet_order_id").
		Joins("JOIN diet_types dt ON dt.id = o.diet_type_id").
		Joins("JOIN patients p ON p.id = o.patient_id").
		Joins("LEFT JOIN admissions ad ON ad.id = o.admission_id").
		Joins("LEFT JOIN bed_assignments ba ON ba.admission_id = ad.id AND ba.end_at IS NULL").
		Joins("LEFT JOIN beds b ON b.id = ba.bed_id").
		Joins("LEFT JOIN wards w ON w.id = b.ward_id").
		Joins("LEFT JOIN employees e ON e.id = m.delivered_by").
		Where("m.service_date = ?::date", q.Date.Format("2006-01-02"))
	if q.MealTime != "" {
		tx = tx.Where("m.meal_time = ?", q.MealTime)
	}
	if q.WardID > 0 {
		tx = tx.Where("w.id = ?", q.WardID)
	}
	if q.Status != "" {
		tx = tx.Where("m.status = ?", q.Status)
	}
	var rows []MealRow
	err := tx.Order(`array_position(ARRAY['PAGI','SNACK_1','SIANG','SNACK_2','SORE','MALAM']::varchar[], m.meal_time), w.name, b.bed_code`).
		Limit(2000).Scan(&rows).Error
	return rows, err
}

func (r *repository) GetMeal(ctx context.Context, id int64, lock bool) (*Meal, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var m Meal
	if err := tx.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *repository) SaveMeal(ctx context.Context, m *Meal) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(m).Error
}

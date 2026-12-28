package radiology

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul radiology.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	Exams(ctx context.Context, search, modality string, ids []int64) ([]ExamRow, error)
	CreateOrder(ctx context.Context, o *Order) error
	Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error)
	OrderRow(ctx context.Context, id int64) (*OrderRow, error)
	Prior(ctx context.Context, patientID, excludeID int64) ([]OrderRow, error)
	GetOrder(ctx context.Context, id int64, lock bool) (*Order, error)
	SaveOrder(ctx context.Context, o *Order) error
	StudyRow(ctx context.Context, orderID int64) (*StudyRow, error)
	GetStudy(ctx context.Context, orderID int64) (*Study, error)
	SaveStudy(ctx context.Context, s *Study) error
	ReportRow(ctx context.Context, orderID int64) (*ReportRow, error)
	GetReport(ctx context.Context, orderID int64, lock bool) (*Report, error)
	SaveReport(ctx context.Context, r *Report) error
	IsRadiologist(ctx context.Context, doctorID int64) (bool, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func (r *repository) Exams(ctx context.Context, search, modality string, ids []int64) ([]ExamRow, error) {
	tx := r.db.WithContext(ctx).Table("rad_exams").
		Select("id, code, name, modality, body_part, contrast_required, est_minutes").
		Where("deleted_at IS NULL AND is_active")
	if len(ids) > 0 {
		tx = tx.Where("id IN ?", ids)
	}
	if modality != "" {
		tx = tx.Where("modality = ?", modality)
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(name) LIKE ? OR lower(code) LIKE ? OR lower(coalesce(body_part,'')) LIKE ?", like, like, like)
	}
	var rows []ExamRow
	err := tx.Order("modality, name").Limit(300).Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateOrder(ctx context.Context, o *Order) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *repository) base(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("rad_orders o").
		Select(`o.id, o.order_no, o.accession_no, o.registration_id, rg.registration_no, rg.visit_type, o.patient_id, p.medical_record_no,
			p.full_name AS patient_name, p.gender, p.birth_date, p.allergy_summary,
			coalesce((SELECT w.name || ' / ' || b.bed_code FROM admissions ad
				JOIN bed_assignments ba ON ba.admission_id = ad.id AND ba.end_at IS NULL
				JOIN beds b ON b.id = ba.bed_id JOIN wards w ON w.id = b.ward_id
				WHERE ad.registration_id = rg.id AND ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG') LIMIT 1),
				(SELECT pc.name FROM polyclinics pc WHERE pc.id = rg.polyclinic_id), rg.visit_type) AS location,
			o.exam_id, x.code AS exam_code, x.name AS exam_name, x.modality, x.body_part, x.contrast_required,
			e.full_name AS ordered_by_name, o.priority, o.clinical_info, o.pregnancy_status, o.creatinine_value, o.scheduled_at,
			o.modality_aet, o.worklist_sent_at, o.status, o.ordered_at,
			coalesce((SELECT rr.is_critical FROM rad_reports rr WHERE rr.order_id = o.id AND rr.deleted_at IS NULL), FALSE) AS is_critical`).
		Joins("JOIN registrations rg ON rg.id = o.registration_id").
		Joins("JOIN patients p ON p.id = o.patient_id").
		Joins("JOIN rad_exams x ON x.id = o.exam_id").
		Joins("LEFT JOIN employees e ON e.id = o.ordered_by").
		Where("o.deleted_at IS NULL")
}

func (r *repository) Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error) {
	tx := r.base(ctx)
	if q.RegistrationID > 0 {
		tx = tx.Where("o.registration_id = ?", q.RegistrationID)
	}
	if q.Status != "" {
		tx = tx.Where("o.status = ?", q.Status)
	} else if q.Active {
		tx = tx.Where("o.status NOT IN ('FINAL','BATAL')")
	}
	if q.Modality != "" {
		tx = tx.Where("x.modality = ?", q.Modality)
	}
	if q.Date != nil {
		tx = tx.Where("coalesce(o.scheduled_at, o.ordered_at) >= ? AND coalesce(o.scheduled_at, o.ordered_at) < ?", *q.Date, q.Date.AddDate(0, 0, 1))
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(o.order_no) LIKE ? OR lower(o.accession_no) LIKE ?", like, like, like, like)
	}
	var rows []OrderRow
	err := tx.Order("CASE o.priority WHEN 'CITO' THEN 0 WHEN 'URGENT' THEN 1 ELSE 2 END, coalesce(o.scheduled_at, o.ordered_at)").Limit(300).Scan(&rows).Error
	return rows, err
}

func (r *repository) OrderRow(ctx context.Context, id int64) (*OrderRow, error) {
	var rows []OrderRow
	if err := r.base(ctx).Where("o.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) Prior(ctx context.Context, patientID, excludeID int64) ([]OrderRow, error) {
	var rows []OrderRow
	err := r.base(ctx).Where("o.patient_id = ? AND o.id <> ? AND o.status = 'FINAL'", patientID, excludeID).
		Order("o.ordered_at DESC").Limit(20).Scan(&rows).Error
	return rows, err
}

func (r *repository) GetOrder(ctx context.Context, id int64, lock bool) (*Order, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var o Order
	if err := tx.First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *repository) SaveOrder(ctx context.Context, o *Order) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(o).Error
}

func (r *repository) StudyRow(ctx context.Context, orderID int64) (*StudyRow, error) {
	var rows []StudyRow
	err := r.db.WithContext(ctx).Table("rad_studies s").
		Select(`s.id, s.study_instance_uid, s.modality, s.study_date, s.series_count, s.image_count, s.pacs_viewer_url,
			e.full_name AS performed_by_name, s.dose_dlp_mgycm`).
		Joins("LEFT JOIN employees e ON e.id = s.performed_by").
		Where("s.order_id = ?", orderID).Order("s.id DESC").Limit(1).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func (r *repository) GetStudy(ctx context.Context, orderID int64) (*Study, error) {
	var s Study
	if err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Order("id DESC").First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) SaveStudy(ctx context.Context, s *Study) error {
	if s.ID == 0 {
		return r.db.WithContext(ctx).Create(s).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(s).Error
}

func (r *repository) ReportRow(ctx context.Context, orderID int64) (*ReportRow, error) {
	var rows []ReportRow
	err := r.db.WithContext(ctx).Table("rad_reports rr").
		Select(`rr.id, rr.findings, rr.impression, rr.recommendation,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS radiologist_name,
			rr.is_critical, rr.status, rr.verified_at, rr.signature_hash, rr.updated_at`).
		Joins("LEFT JOIN doctors d ON d.id = rr.radiologist_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Where("rr.order_id = ? AND rr.deleted_at IS NULL", orderID).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func (r *repository) GetReport(ctx context.Context, orderID int64, lock bool) (*Report, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var rep Report
	if err := tx.Where("order_id = ?", orderID).First(&rep).Error; err != nil {
		return nil, err
	}
	return &rep, nil
}

func (r *repository) SaveReport(ctx context.Context, rep *Report) error {
	if rep.ID == 0 {
		return r.db.WithContext(ctx).Create(rep).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(rep).Error
}

func (r *repository) IsRadiologist(ctx context.Context, doctorID int64) (bool, error) {
	var ok bool
	err := r.db.WithContext(ctx).Raw("SELECT coalesce((SELECT is_radiologist FROM doctors WHERE id = ? AND deleted_at IS NULL), FALSE)", doctorID).Scan(&ok).Error
	return ok, err
}

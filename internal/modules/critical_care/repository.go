package critical_care

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul critical_care.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	Wards(ctx context.Context) ([]WardRow, error)
	Patients(ctx context.Context, wardID int64, search string, registrationID int64) ([]PatientRow, error)
	ActiveAdmissionID(ctx context.Context, registrationID int64) (*int64, error)

	Flowsheets(ctx context.Context, registrationID int64, from, to time.Time) ([]FlowsheetRow, error)
	FlowsheetAt(ctx context.Context, registrationID int64, at time.Time) (*Flowsheet, error)
	SaveFlowsheet(ctx context.Context, f *Flowsheet) error
	GetFlowsheet(ctx context.Context, id int64) (*Flowsheet, error)
	DeleteFlowsheet(ctx context.Context, id int64) error

	Fluids(ctx context.Context, registrationID int64, from, to time.Time) ([]FluidRow, error)
	FluidDaily(ctx context.Context, registrationID int64) ([]FluidDay, error)
	UrineSince(ctx context.Context, registrationID int64, since time.Time) (decimal.Decimal, error)
	LatestWeight(ctx context.Context, patientID int64) (*decimal.Decimal, error)
	CreateFluid(ctx context.Context, f *Fluid) error
	GetFluid(ctx context.Context, id int64) (*Fluid, error)
	DeleteFluid(ctx context.Context, id int64) error

	Ventilators(ctx context.Context, registrationID int64, limit int) ([]VentilatorRow, error)
	FirstVentilatorAt(ctx context.Context, registrationID int64) (*time.Time, error)
	CreateVentilator(ctx context.Context, v *Ventilator) error

	Scores(ctx context.Context, registrationID int64, scoreType string) ([]ScoreRow, error)
	CreateScore(ctx context.Context, s *Score) error
	ScoreRow(ctx context.Context, id int64) (*ScoreRow, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func (r *repository) Wards(ctx context.Context) ([]WardRow, error) {
	var rows []WardRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT w.id, w.code, w.name, w.ward_class,
		       count(b.id) FILTER (WHERE b.is_active AND b.deleted_at IS NULL) AS total_beds,
		       count(b.id) FILTER (WHERE b.status = 'OCCUPIED' AND b.deleted_at IS NULL) AS occupied
		FROM wards w
		LEFT JOIN beds b ON b.ward_id = w.id
		WHERE w.is_critical_care AND w.is_active AND w.deleted_at IS NULL
		GROUP BY w.id ORDER BY w.name`).Scan(&rows).Error
	return rows, err
}

// Patients: admisi aktif yang bed terbukanya berada di ruang intensif (atau satu registrasi tertentu).
func (r *repository) Patients(ctx context.Context, wardID int64, search string, registrationID int64) ([]PatientRow, error) {
	tx := r.db.WithContext(ctx).Table("admissions ad").
		Select(`ad.registration_id, ad.id AS admission_id, ad.admission_no, p.id AS patient_id, p.medical_record_no,
			p.full_name AS patient_name, p.gender, p.birth_date, w.id AS ward_id, w.name AS ward_name, w.ward_class, b.bed_code,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS dpjp_name,
			ad.admitted_at, ad.diagnosis_on_admit, py.name AS payer_name,
			EXISTS (SELECT 1 FROM ventilator_records v WHERE v.registration_id = ad.registration_id AND v.deleted_at IS NULL
			        AND v.recorded_at >= now() - interval '24 hours' AND upper(v.mode) NOT IN ('LEPAS','EKSTUBASI','OFF')) AS on_ventilator,
			(SELECT max(f.recorded_at) FROM icu_flowsheets f WHERE f.registration_id = ad.registration_id AND f.deleted_at IS NULL) AS last_recorded_at,
			(SELECT fb.balance_ml FROM v_fluid_balance_daily fb WHERE fb.registration_id = ad.registration_id
			        AND fb.balance_date = (now() AT TIME ZONE 'Asia/Jakarta')::date) AS balance_today_ml,
			(SELECT vs.weight_kg FROM vital_signs vs WHERE vs.patient_id = p.id AND vs.weight_kg IS NOT NULL AND vs.deleted_at IS NULL
			        ORDER BY vs.measured_at DESC LIMIT 1) AS weight_kg,
			(SELECT cs.total_score FROM clinical_scores cs WHERE cs.registration_id = ad.registration_id AND cs.score_type = 'NEWS2'
			        AND cs.deleted_at IS NULL ORDER BY cs.scored_at DESC LIMIT 1) AS last_news2,
			(SELECT cs.total_score FROM clinical_scores cs WHERE cs.registration_id = ad.registration_id AND cs.score_type = 'SOFA'
			        AND cs.deleted_at IS NULL ORDER BY cs.scored_at DESC LIMIT 1) AS last_sofa`).
		Joins("JOIN patients p ON p.id = ad.patient_id").
		Joins("JOIN registrations rg ON rg.id = ad.registration_id").
		Joins("JOIN payers py ON py.id = rg.payer_id").
		Joins("JOIN bed_assignments ba ON ba.admission_id = ad.id AND ba.end_at IS NULL").
		Joins("JOIN beds b ON b.id = ba.bed_id").
		Joins("JOIN wards w ON w.id = b.ward_id").
		Joins("LEFT JOIN doctors d ON d.id = ad.dpjp_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Where("ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG')")
	if registrationID > 0 {
		tx = tx.Where("ad.registration_id = ?", registrationID)
	} else {
		tx = tx.Where("w.is_critical_care")
	}
	if wardID > 0 {
		tx = tx.Where("w.id = ?", wardID)
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(b.bed_code) LIKE ?", like, like, like)
	}
	var rows []PatientRow
	err := tx.Order("w.name, b.bed_code").Limit(300).Scan(&rows).Error
	return rows, err
}

func (r *repository) ActiveAdmissionID(ctx context.Context, registrationID int64) (*int64, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Raw(`SELECT id FROM admissions WHERE registration_id = ? AND deleted_at IS NULL
		AND status IN ('DIRAWAT','PERSIAPAN_PULANG') ORDER BY id DESC LIMIT 1`, registrationID).Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return &ids[0], nil
}

func (r *repository) Flowsheets(ctx context.Context, registrationID int64, from, to time.Time) ([]FlowsheetRow, error) {
	var rows []struct {
		FlowsheetRow
		InotropesRaw *string `gorm:"column:inotropes_raw"`
		InfusionsRaw *string `gorm:"column:infusions_raw"`
	}
	err := r.db.WithContext(ctx).Table("icu_flowsheets f").
		Select(`f.id, f.recorded_at, f.heart_rate, f.systolic, f.diastolic, f.map_mmhg, f.respiratory_rate, f.spo2, f.temperature_c,
			f.cvp_cmh2o, f.gcs_total, f.rass_score, f.pain_score, f.inotropes::text AS inotropes_raw, f.infusions::text AS infusions_raw,
			f.nursing_notes, e.full_name AS recorded_by_name`).
		Joins("LEFT JOIN employees e ON e.id = f.recorded_by").
		Where("f.registration_id = ? AND f.deleted_at IS NULL AND f.recorded_at BETWEEN ? AND ?", registrationID, from, to).
		Order("f.recorded_at").Scan(&rows).Error
	out := make([]FlowsheetRow, 0, len(rows))
	for _, x := range rows {
		row := x.FlowsheetRow
		row.Inotropes, row.Infusions = rawJSON(x.InotropesRaw), rawJSON(x.InfusionsRaw)
		out = append(out, row)
	}
	return out, err
}

// FlowsheetAt membaca baris pada jam tertentu termasuk yang terhapus (UNIQUE tidak memandang deleted_at), dikunci.
func (r *repository) FlowsheetAt(ctx context.Context, registrationID int64, at time.Time) (*Flowsheet, error) {
	var f Flowsheet
	err := r.db.WithContext(ctx).Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("registration_id = ? AND recorded_at = ?", registrationID, at).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *repository) SaveFlowsheet(ctx context.Context, f *Flowsheet) error {
	if f.ID == 0 {
		return r.db.WithContext(ctx).Create(f).Error
	}
	return r.db.WithContext(ctx).Unscoped().Omit("created_at").Save(f).Error
}

func (r *repository) GetFlowsheet(ctx context.Context, id int64) (*Flowsheet, error) {
	var f Flowsheet
	if err := r.db.WithContext(ctx).First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *repository) DeleteFlowsheet(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Flowsheet{}, id).Error
}

func (r *repository) Fluids(ctx context.Context, registrationID int64, from, to time.Time) ([]FluidRow, error) {
	var rows []FluidRow
	err := r.db.WithContext(ctx).Table("fluid_balance_entries f").
		Select("f.id, f.recorded_at, f.direction, f.fluid_type, f.description, f.volume_ml, e.full_name AS recorded_by").
		Joins("LEFT JOIN employees e ON e.id = f.recorded_by").
		Where("f.registration_id = ? AND f.deleted_at IS NULL AND f.recorded_at >= ? AND f.recorded_at < ?", registrationID, from, to).
		Order("f.recorded_at DESC, f.id DESC").Scan(&rows).Error
	return rows, err
}

func (r *repository) FluidDaily(ctx context.Context, registrationID int64) ([]FluidDay, error) {
	var rows []FluidDay
	err := r.db.WithContext(ctx).Raw(`SELECT balance_date, intake_ml, output_ml, balance_ml FROM v_fluid_balance_daily
		WHERE registration_id = ? ORDER BY balance_date`, registrationID).Scan(&rows).Error
	return rows, err
}

func (r *repository) UrineSince(ctx context.Context, registrationID int64, since time.Time) (decimal.Decimal, error) {
	var v decimal.Decimal
	err := r.db.WithContext(ctx).Raw(`SELECT coalesce(sum(volume_ml), 0) FROM fluid_balance_entries
		WHERE registration_id = ? AND direction = 'OUTPUT' AND fluid_type = 'URINE' AND deleted_at IS NULL AND recorded_at >= ?`,
		registrationID, since).Scan(&v).Error
	return v, err
}

func (r *repository) LatestWeight(ctx context.Context, patientID int64) (*decimal.Decimal, error) {
	var rows []decimal.Decimal
	err := r.db.WithContext(ctx).Raw(`SELECT weight_kg FROM vital_signs WHERE patient_id = ? AND weight_kg > 0 AND deleted_at IS NULL
		ORDER BY measured_at DESC LIMIT 1`, patientID).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func (r *repository) CreateFluid(ctx context.Context, f *Fluid) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *repository) GetFluid(ctx context.Context, id int64) (*Fluid, error) {
	var f Fluid
	if err := r.db.WithContext(ctx).First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *repository) DeleteFluid(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Fluid{}, id).Error
}

func (r *repository) Ventilators(ctx context.Context, registrationID int64, limit int) ([]VentilatorRow, error) {
	var rows []VentilatorRow
	err := r.db.WithContext(ctx).Table("ventilator_records v").
		Select("v.*, e.full_name AS recorded_by_name").
		Joins("LEFT JOIN employees e ON e.id = v.recorded_by").
		Where("v.registration_id = ? AND v.deleted_at IS NULL", registrationID).
		Order("v.recorded_at DESC").Limit(limit).Scan(&rows).Error
	return rows, err
}

func (r *repository) FirstVentilatorAt(ctx context.Context, registrationID int64) (*time.Time, error) {
	var t *time.Time
	err := r.db.WithContext(ctx).Raw(`SELECT min(recorded_at) FROM ventilator_records WHERE registration_id = ? AND deleted_at IS NULL`,
		registrationID).Scan(&t).Error
	return t, err
}

func (r *repository) CreateVentilator(ctx context.Context, v *Ventilator) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *repository) scoreBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("clinical_scores s").
		Select("s.id, s.score_type, s.total_score, s.components::text AS components_raw, s.interpretation, s.scored_at, e.full_name AS scored_by").
		Joins("LEFT JOIN employees e ON e.id = s.scored_by").
		Where("s.deleted_at IS NULL")
}

type scoreScan struct {
	ScoreRow
	ComponentsRaw *string `gorm:"column:components_raw"`
}

func (x scoreScan) row() ScoreRow {
	out := x.ScoreRow
	out.Components = rawJSON(x.ComponentsRaw)
	return out
}

func (r *repository) Scores(ctx context.Context, registrationID int64, scoreType string) ([]ScoreRow, error) {
	tx := r.scoreBase(ctx).Where("s.registration_id = ?", registrationID)
	if scoreType != "" {
		tx = tx.Where("s.score_type = ?", scoreType)
	}
	var rows []scoreScan
	err := tx.Order("s.scored_at DESC").Limit(300).Scan(&rows).Error
	out := make([]ScoreRow, 0, len(rows))
	for _, x := range rows {
		out = append(out, x.row())
	}
	return out, err
}

func (r *repository) CreateScore(ctx context.Context, s *Score) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *repository) ScoreRow(ctx context.Context, id int64) (*ScoreRow, error) {
	var rows []scoreScan
	if err := r.scoreBase(ctx).Where("s.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	row := rows[0].row()
	return &row, nil
}

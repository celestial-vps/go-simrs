package emergency

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul emergency.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	Board(ctx context.Context, activeOnly bool, search string) ([]BoardItem, error)
	BoardItem(ctx context.Context, registrationID int64) (*BoardItem, error)
	GetTriage(ctx context.Context, registrationID int64, lock bool) (*Triage, error)
	SaveTriage(ctx context.Context, t *Triage) error
	CreateVital(ctx context.Context, regID, patientID int64, req TriageRequest, by int64) (int64, error)
	Activations(ctx context.Context, activeOnly bool) ([]ActivationRow, error)
	ActivationRow(ctx context.Context, id int64) (*ActivationRow, error)
	GetActivation(ctx context.Context, id int64, lock bool) (*Activation, error)
	CreateActivation(ctx context.Context, a *Activation) error
	UpdateActivation(ctx context.Context, id int64, fields map[string]any) error
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func (r *repository) base(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("registrations rg").
		Select(`rg.id AS registration_id, rg.registration_no, rg.registration_at, rg.status, p.id AS patient_id, p.medical_record_no,
			p.full_name AS patient_name, p.gender, p.birth_date, py.name AS payer_name,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS doctor_name,
			tr.id AS triage_id, tr.level, tr.color, tr.chief_complaint, tr.triaged_at, tr.seen_by_doctor_at, tr.response_minutes,
			(SELECT ea.code_type FROM emergency_activations ea WHERE ea.registration_id = rg.id AND ea.ended_at IS NULL ORDER BY ea.id DESC LIMIT 1) AS active_code`).
		Joins("JOIN patients p ON p.id = rg.patient_id").
		Joins("JOIN payers py ON py.id = rg.payer_id").
		Joins("LEFT JOIN doctors d ON d.id = rg.doctor_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Joins("LEFT JOIN triage_records tr ON tr.registration_id = rg.id AND tr.deleted_at IS NULL").
		Where("rg.deleted_at IS NULL AND rg.visit_type IN ('IGD','PONEK')")
}

func (r *repository) Board(ctx context.Context, activeOnly bool, search string) ([]BoardItem, error) {
	tx := r.base(ctx)
	if activeOnly {
		tx = tx.Where("rg.status NOT IN ('SELESAI','BATAL','PULANG','DIRAWAT')")
	} else {
		tx = tx.Where("rg.registration_at >= CURRENT_DATE - 1")
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(rg.registration_no) LIKE ?", like, like, like)
	}
	var rows []BoardItem
	err := tx.Order("coalesce(tr.level, 0), rg.registration_at").Limit(200).Scan(&rows).Error
	return rows, err
}

func (r *repository) BoardItem(ctx context.Context, registrationID int64) (*BoardItem, error) {
	var rows []BoardItem
	if err := r.base(ctx).Where("rg.id = ?", registrationID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetTriage(ctx context.Context, registrationID int64, lock bool) (*Triage, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var t Triage
	if err := tx.Where("registration_id = ?", registrationID).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *repository) SaveTriage(ctx context.Context, t *Triage) error {
	if t.ID == 0 {
		return r.db.WithContext(ctx).Create(t).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(t).Error
}

func (r *repository) CreateVital(ctx context.Context, regID, patientID int64, q TriageRequest, by int64) (int64, error) {
	var id int64
	err := r.db.WithContext(ctx).Raw(`
		INSERT INTO vital_signs (registration_id, patient_id, systolic, diastolic, heart_rate, respiratory_rate, spo2, temperature_c,
		                         gcs_eye, gcs_verbal, gcs_motor, pain_score, measured_by)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?) RETURNING id`,
		regID, patientID, q.Systolic, q.Diastolic, q.HeartRate, q.RespiratoryRate, q.SpO2, q.TemperatureC, q.GCSEye, q.GCSVerbal, q.GCSMotor, q.PainScore, by).
		Scan(&id).Error
	return id, err
}

func (r *repository) actBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("emergency_activations a").
		Select(`a.id, a.registration_id, p.full_name AS patient_name, p.medical_record_no, a.code_type, a.location, u.full_name AS activated_by_name,
			a.activated_at, a.team_arrived_at, extract(epoch FROM a.team_arrived_at - a.activated_at)::int AS response_seconds,
			a.door_to_needle_minutes, a.ended_at, a.outcome, coalesce(a.team_members, '[]'::jsonb) AS team_members, a.notes`).
		Joins("LEFT JOIN patients p ON p.id = a.patient_id").
		Joins("LEFT JOIN users u ON u.id = a.activated_by")
}

func (r *repository) Activations(ctx context.Context, activeOnly bool) ([]ActivationRow, error) {
	tx := r.actBase(ctx)
	if activeOnly {
		tx = tx.Where("a.ended_at IS NULL")
	} else {
		tx = tx.Where("a.activated_at >= now() - interval '7 days'")
	}
	var rows []ActivationRow
	err := tx.Order("a.activated_at DESC").Limit(100).Scan(&rows).Error
	return rows, err
}

func (r *repository) ActivationRow(ctx context.Context, id int64) (*ActivationRow, error) {
	var rows []ActivationRow
	if err := r.actBase(ctx).Where("a.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetActivation(ctx context.Context, id int64, lock bool) (*Activation, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var a Activation
	if err := tx.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) CreateActivation(ctx context.Context, a *Activation) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *repository) UpdateActivation(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Activation{}).Where("id = ?", id).Updates(fields).Error
}

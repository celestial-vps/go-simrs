package adt

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul adt.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	BedMap(ctx context.Context, q BedMapQuery) ([]bedMapRow, error)
	ListWards(ctx context.Context) ([]Ward, error)
	LockBed(ctx context.Context, id int64) (*Bed, error)
	UpdateBedStatus(ctx context.Context, id int64, status string) error
	BedHasOpenAssignment(ctx context.Context, bedID int64) (bool, error)

	ExpireReservations(ctx context.Context) (int64, error)
	ActiveReservationForBed(ctx context.Context, bedID int64) (*Reservation, error)
	ListReservations(ctx context.Context, status string, page, perPage int) ([]ReservationResponse, int64, error)
	GetReservation(ctx context.Context, id int64, lock bool) (*Reservation, error)
	CreateReservation(ctx context.Context, r *Reservation) error
	UpdateReservation(ctx context.Context, id int64, fields map[string]any) error

	GetPatient(ctx context.Context, id int64) (*patientRef, error)
	DoctorExists(ctx context.Context, id int64) (bool, error)

	ListAdmissions(ctx context.Context, q AdmissionQuery) ([]admissionRow, int64, error)
	GetAdmissionRow(ctx context.Context, id int64) (*admissionRow, error)
	GetAdmission(ctx context.Context, id int64, lock bool) (*Admission, error)
	CreateAdmission(ctx context.Context, a *Admission) error
	UpdateAdmission(ctx context.Context, id int64, fields map[string]any) error
	OpenAssignment(ctx context.Context, admissionID int64) (*Assignment, error)
	CreateAssignment(ctx context.Context, a *Assignment) error
	CloseAssignment(ctx context.Context, id int64, at time.Time) error
	History(ctx context.Context, admissionID int64) ([]assignmentRow, error)

	GetPlan(ctx context.Context, admissionID int64) (*DischargePlan, error)
	SavePlan(ctx context.Context, p *DischargePlan) error

	UpdateRegistration(ctx context.Context, id int64, fields map[string]any) error
	MarkPatientDeceased(ctx context.Context, patientID int64, at time.Time) error
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

// ---------------------------------------------------------------- Bed

func (r *repository) BedMap(ctx context.Context, q BedMapQuery) ([]bedMapRow, error) {
	tx := r.db.WithContext(ctx).Table("v_bed_map v").
		Select(`v.bed_id, v.bed_code, v.bed_status, v.room_id, v.room_name, v.ward_id, v.ward_name, v.ward_class,
			w.gender_policy, w.is_critical_care, v.admission_id, v.patient_id, v.medical_record_no, v.patient_name,
			p.gender AS patient_gender, v.occupied_since,
			br.id AS reservation_id, rp.full_name AS reserved_for, br.reserved_until`).
		Joins("JOIN wards w ON w.id = v.ward_id AND w.deleted_at IS NULL AND w.is_active").
		Joins("JOIN beds b ON b.id = v.bed_id AND b.is_active").
		Joins("LEFT JOIN patients p ON p.id = v.patient_id").
		Joins(`LEFT JOIN LATERAL (SELECT x.id, x.patient_id, x.reserved_until FROM bed_reservations x
			WHERE x.bed_id = v.bed_id AND x.status = 'AKTIF' ORDER BY x.reserved_from LIMIT 1) br ON TRUE`).
		Joins("LEFT JOIN patients rp ON rp.id = br.patient_id")
	if q.WardID > 0 {
		tx = tx.Where("v.ward_id = ?", q.WardID)
	}
	if q.WardClass != "" {
		tx = tx.Where("v.ward_class = ?", q.WardClass)
	}
	if q.Status != "" {
		tx = tx.Where("v.bed_status = ?", q.Status)
	}
	var rows []bedMapRow
	err := tx.Order("v.ward_name, v.room_name, v.bed_code").Scan(&rows).Error
	return rows, err
}

func (r *repository) ListWards(ctx context.Context) ([]Ward, error) {
	var rows []Ward
	err := r.db.WithContext(ctx).Where("is_active").Order("name").Find(&rows).Error
	return rows, err
}

func (r *repository) LockBed(ctx context.Context, id int64) (*Bed, error) {
	// Kunci baris bed dulu; relasi bangsal dibaca tanpa kunci.
	if err := r.db.WithContext(ctx).Exec("SELECT id FROM beds WHERE id = ? AND deleted_at IS NULL FOR UPDATE", id).Error; err != nil {
		return nil, err
	}
	var b Bed
	err := r.db.WithContext(ctx).Preload("Ward").First(&b, id).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repository) UpdateBedStatus(ctx context.Context, id int64, status string) error {
	return r.db.WithContext(ctx).Model(&Bed{}).Where("id = ?", id).Update("status", status).Error
}

func (r *repository) BedHasOpenAssignment(ctx context.Context, bedID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Assignment{}).Where("bed_id = ? AND end_at IS NULL", bedID).Count(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------- Reservasi

// ExpireReservations menandai reservasi lewat waktu sebagai KEDALUWARSA dan membebaskan bed-nya.
func (r *repository) ExpireReservations(ctx context.Context) (int64, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Raw(`
		UPDATE bed_reservations SET status = 'KEDALUWARSA'
		 WHERE status = 'AKTIF' AND reserved_until < now()
		RETURNING bed_id`).Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	err = r.db.WithContext(ctx).Exec(`
		UPDATE beds b SET status = 'AVAILABLE'
		 WHERE b.id IN ? AND b.status = 'RESERVED'
		   AND NOT EXISTS (SELECT 1 FROM bed_reservations x WHERE x.bed_id = b.id AND x.status = 'AKTIF')`, ids).Error
	return int64(len(ids)), err
}

func (r *repository) ActiveReservationForBed(ctx context.Context, bedID int64) (*Reservation, error) {
	var res Reservation
	err := r.db.WithContext(ctx).Where("bed_id = ? AND status = 'AKTIF'", bedID).Order("reserved_from").First(&res).Error
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *repository) ListReservations(ctx context.Context, status string, page, perPage int) ([]ReservationResponse, int64, error) {
	base := func() *gorm.DB {
		tx := r.db.WithContext(ctx).Table("bed_reservations br").
			Joins("JOIN patients p ON p.id = br.patient_id").
			Joins("JOIN beds b ON b.id = br.bed_id").
			Joins("JOIN wards w ON w.id = b.ward_id")
		if status != "" {
			tx = tx.Where("br.status = ?", status)
		}
		return tx
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ReservationResponse
	err := base().Select(`br.id, br.patient_id, p.full_name AS patient_name, p.medical_record_no, br.bed_id, b.bed_code,
			w.name AS ward_name, br.registration_id, br.reserved_from, br.reserved_until, br.status, br.notes, br.created_at`).
		Order("br.reserved_from DESC").Limit(perPage).Offset((page - 1) * perPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) GetReservation(ctx context.Context, id int64, lock bool) (*Reservation, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var res Reservation
	if err := tx.First(&res, id).Error; err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *repository) CreateReservation(ctx context.Context, res *Reservation) error {
	return r.db.WithContext(ctx).Create(res).Error
}

func (r *repository) UpdateReservation(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Reservation{}).Where("id = ?", id).Updates(fields).Error
}

// ---------------------------------------------------------------- Referensi

func (r *repository) GetPatient(ctx context.Context, id int64) (*patientRef, error) {
	var rows []patientRef
	err := r.db.WithContext(ctx).Raw(`SELECT id, medical_record_no, full_name, gender, status, is_deceased
		FROM patients WHERE id = ? AND deleted_at IS NULL`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) DoctorExists(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("doctors").Where("id = ? AND deleted_at IS NULL", id).Count(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------- Admisi

func (r *repository) admissionBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("admissions a").
		Select(`a.*, rg.registration_no, py.name AS payer_name, p.medical_record_no, p.full_name AS patient_name,
			p.gender AS patient_gender, p.birth_date AS patient_birth,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS dpjp_name,
			ba.bed_id, b.bed_code, rm.name AS room_name, w.id AS ward_id, w.name AS ward_name, w.ward_class`).
		Joins("JOIN registrations rg ON rg.id = a.registration_id").
		Joins("JOIN payers py ON py.id = rg.payer_id").
		Joins("JOIN patients p ON p.id = a.patient_id").
		Joins("LEFT JOIN doctors d ON d.id = a.dpjp_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Joins(`LEFT JOIN LATERAL (SELECT x.bed_id FROM bed_assignments x WHERE x.admission_id = a.id
			ORDER BY (x.end_at IS NULL) DESC, x.start_at DESC LIMIT 1) ba ON TRUE`).
		Joins("LEFT JOIN beds b ON b.id = ba.bed_id").
		Joins("LEFT JOIN rooms rm ON rm.id = b.room_id").
		Joins("LEFT JOIN wards w ON w.id = b.ward_id").
		Where("a.deleted_at IS NULL")
}

func (r *repository) ListAdmissions(ctx context.Context, q AdmissionQuery) ([]admissionRow, int64, error) {
	tx := r.admissionBase(ctx)
	switch q.Status {
	case "":
	case "AKTIF":
		tx = tx.Where("a.status IN ('DIRAWAT','PERSIAPAN_PULANG')")
	default:
		tx = tx.Where("a.status = ?", q.Status)
	}
	if q.WardID > 0 {
		tx = tx.Where("w.id = ?", q.WardID)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(a.admission_no) LIKE ? OR lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(coalesce(b.bed_code,'')) LIKE ?",
			like, like, like, like)
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []admissionRow
	err := tx.Order("a.admitted_at DESC").Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) GetAdmissionRow(ctx context.Context, id int64) (*admissionRow, error) {
	var rows []admissionRow
	if err := r.admissionBase(ctx).Where("a.id = ?", id).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetAdmission(ctx context.Context, id int64, lock bool) (*Admission, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var a Admission
	if err := tx.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) CreateAdmission(ctx context.Context, a *Admission) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *repository) UpdateAdmission(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Admission{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) OpenAssignment(ctx context.Context, admissionID int64) (*Assignment, error) {
	var a Assignment
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("admission_id = ? AND end_at IS NULL", admissionID).First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) CreateAssignment(ctx context.Context, a *Assignment) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *repository) CloseAssignment(ctx context.Context, id int64, at time.Time) error {
	return r.db.WithContext(ctx).Model(&Assignment{}).Where("id = ? AND end_at IS NULL", id).Update("end_at", at).Error
}

func (r *repository) History(ctx context.Context, admissionID int64) ([]assignmentRow, error) {
	var rows []assignmentRow
	err := r.db.WithContext(ctx).Table("bed_assignments ba").
		Select("ba.*, b.bed_code, rm.name AS room_name, w.name AS ward_name, w.ward_class").
		Joins("JOIN beds b ON b.id = ba.bed_id").
		Joins("JOIN rooms rm ON rm.id = b.room_id").
		Joins("JOIN wards w ON w.id = b.ward_id").
		Where("ba.admission_id = ?", admissionID).Order("ba.start_at").Scan(&rows).Error
	return rows, err
}

// ---------------------------------------------------------------- Rencana pulang

func (r *repository) GetPlan(ctx context.Context, admissionID int64) (*DischargePlan, error) {
	var p DischargePlan
	if err := r.db.WithContext(ctx).Where("admission_id = ?", admissionID).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) SavePlan(ctx context.Context, p *DischargePlan) error {
	if p.ID == 0 {
		return r.db.WithContext(ctx).Create(p).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(p).Error
}

// ---------------------------------------------------------------- Lintas modul

func (r *repository) UpdateRegistration(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Table("registrations").Where("id = ?", id).Updates(fields).Error
}

func (r *repository) MarkPatientDeceased(ctx context.Context, patientID int64, at time.Time) error {
	return r.db.WithContext(ctx).Table("patients").Where("id = ?", patientID).
		Updates(map[string]any{"is_deceased": true, "deceased_at": at}).Error
}

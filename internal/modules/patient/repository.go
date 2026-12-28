package patient

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// dupRow adalah baris hasil pencarian kemiripan pasien.
type dupRow struct {
	ID        int64
	SameNIK   bool
	SameBPJS  bool
	SameBirth bool
	SameSex   bool
	SamePhone bool
	NameSim   float64
}

// patientRef adalah kolom yang menunjuk ke patients(id) di tabel lain (dipakai saat merge).
type patientRef struct {
	Table  string
	Column string
}

// Repository adalah akses data modul patient.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	DB() *gorm.DB

	List(ctx context.Context, q ListQuery) ([]Patient, int64, error)
	Get(ctx context.Context, id int64, lock bool) (*Patient, error)
	GetUnscopedStatus(ctx context.Context, id int64) (*Patient, error)
	LockPair(ctx context.Context, a, b int64) error
	MRNExists(ctx context.Context, mrn string, exceptID int64) (bool, error)
	FindActiveByNIK(ctx context.Context, nik string, exceptID int64) (*Patient, error)
	BarcodeExists(ctx context.Context, code string, exceptID int64) (bool, error)
	Create(ctx context.Context, p *Patient) error
	Save(ctx context.Context, p *Patient) error
	UpdateFields(ctx context.Context, id int64, fields map[string]any) error
	SoftDelete(ctx context.Context, id int64) error
	CountRegistrations(ctx context.Context, patientID int64) (int64, error)

	FindSimilar(ctx context.Context, req DuplicateCheckRequest, birth time.Time, limit int) ([]dupRow, error)
	GetMany(ctx context.Context, ids []int64) ([]Patient, error)
	InsertCandidates(ctx context.Context, patientID int64) (int64, error)
	ListCandidates(ctx context.Context, status string, patientID int64, page, perPage int) ([]DuplicateCandidate, int64, error)
	GetCandidate(ctx context.Context, id int64, lock bool) (*DuplicateCandidate, error)
	UpdateCandidate(ctx context.Context, id int64, fields map[string]any) error
	MarkPairMerged(ctx context.Context, a, b, userID int64) error

	PatientRefs(ctx context.Context) ([]patientRef, error)
	MoveRefs(ctx context.Context, ref patientRef, from, to int64) ([]int64, error)
	RevertRefs(ctx context.Context, ref patientRef, ids []int64, from, to int64) (int64, error)
	CreateMergeLog(ctx context.Context, m *MergeLog) error
	GetMergeLog(ctx context.Context, id int64, lock bool) (*MergeLog, error)
	ListMergeLogs(ctx context.Context, patientID int64, page, perPage int) ([]MergeLog, int64, error)
	UpdateMergeLog(ctx context.Context, id int64, fields map[string]any) error

	ListInsurances(ctx context.Context, patientID int64) ([]Insurance, error)
	GetInsurance(ctx context.Context, patientID, id int64) (*Insurance, error)
	CreateInsurance(ctx context.Context, in *Insurance) error
	SaveInsurance(ctx context.Context, in *Insurance) error
	DeleteInsurance(ctx context.Context, id int64) error
	ClearPrimaryInsurance(ctx context.Context, patientID, exceptID int64) error
	GetPayer(ctx context.Context, id int64) (*Payer, error)
	ListPayers(ctx context.Context, payerType string) ([]Payer, error)

	AttachmentPath(ctx context.Context, id int64, ownerTable string, ownerID int64) (string, error)
	CreateOCR(ctx context.Context, d *OCRDocument) error
	ListOCR(ctx context.Context, patientID int64) ([]OCRDocument, error)

	RegistrationBelongs(ctx context.Context, registrationID, patientID int64) (bool, error)
	CountWristbands(ctx context.Context, patientID int64, registrationID *int64) (int64, error)
	CreateWristband(ctx context.Context, w *Wristband) error

	VisitHistory(ctx context.Context, patientID int64, page, perPage int) ([]VisitSummary, int64, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }
func (r *repository) DB() *gorm.DB                  { return r.db }

var sortColumns = map[string]string{
	"medical_record_no": "patients.medical_record_no",
	"full_name":         "patients.full_name",
	"birth_date":        "patients.birth_date",
	"created_at":        "patients.created_at",
}

// ---------------------------------------------------------------- Pasien

func (r *repository) List(ctx context.Context, q ListQuery) ([]Patient, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Patient{})
	if q.Status != "" {
		tx = tx.Where("patients.status = ?", q.Status)
	} else {
		tx = tx.Where("patients.status <> 'MERGED'")
	}
	if q.Gender != "" {
		tx = tx.Where("patients.gender = ?", q.Gender)
	}
	if q.BirthDate != nil {
		tx = tx.Where("patients.birth_date = ?", q.BirthDate.Format("2006-01-02"))
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		like := response.LikePattern(s)
		prefix := response.EscapeLike(s) + "%"
		tx = tx.Where(`lower(patients.full_name) LIKE ? OR patients.medical_record_no LIKE ? OR patients.nik LIKE ?
			OR patients.bpjs_card_no LIKE ? OR patients.phone LIKE ? OR patients.barcode_value = ? OR patients.rfid_tag = ?`,
			like, prefix, prefix, prefix, prefix, s, s)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Patient
	err := tx.Order(response.OrderBy(q.SortBy, q.SortDir, sortColumns, "patients.created_at DESC")).
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) Get(ctx context.Context, id int64, lock bool) (*Patient, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var p Patient
	if err := tx.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) GetUnscopedStatus(ctx context.Context, id int64) (*Patient, error) {
	var p Patient
	if err := r.db.WithContext(ctx).Unscoped().First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// LockPair mengunci dua baris pasien dengan urutan id menaik agar tidak terjadi deadlock.
func (r *repository) LockPair(ctx context.Context, a, b int64) error {
	var ids []int64
	return r.db.WithContext(ctx).Raw(
		"SELECT id FROM patients WHERE id IN (?, ?) AND deleted_at IS NULL ORDER BY id FOR UPDATE", a, b).Scan(&ids).Error
}

func (r *repository) MRNExists(ctx context.Context, mrn string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Patient{}).Where("medical_record_no = ? AND id <> ?", mrn, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) FindActiveByNIK(ctx context.Context, nik string, exceptID int64) (*Patient, error) {
	var p Patient
	err := r.db.WithContext(ctx).Where("nik = ? AND status = 'AKTIF' AND id <> ?", nik, exceptID).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) BarcodeExists(ctx context.Context, code string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Patient{}).Where("barcode_value = ? AND id <> ?", code, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) Create(ctx context.Context, p *Patient) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *repository) Save(ctx context.Context, p *Patient) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(p).Error
}

func (r *repository) UpdateFields(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&Patient{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) SoftDelete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Patient{}, id).Error
}

func (r *repository) CountRegistrations(ctx context.Context, patientID int64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("registrations").Where("patient_id = ? AND deleted_at IS NULL", patientID).Count(&n).Error
	return n, err
}

// ---------------------------------------------------------------- Duplikasi

func (r *repository) FindSimilar(ctx context.Context, req DuplicateCheckRequest, birth time.Time, limit int) ([]dupRow, error) {
	nik := trimPtr(req.NIK)
	bpjs := trimPtr(req.BPJSCardNo)
	phone := digitsOnly(trimPtr(req.Phone))
	name := strings.ToLower(strings.TrimSpace(req.FullName))
	var rows []dupRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT p.id,
		       (?::text <> '' AND p.nik = ?::text)                                              AS same_nik,
		       (?::text <> '' AND p.bpjs_card_no = ?::text)                                     AS same_bpjs,
		       (p.birth_date = ?::date)                                                         AS same_birth,
		       (?::text <> '' AND p.gender = ?::text)                                           AS same_sex,
		       (?::text <> '' AND regexp_replace(coalesce(p.phone,''), '\D', '', 'g') = ?::text) AS same_phone,
		       similarity(lower(p.full_name), ?::text)                                          AS name_sim
		FROM patients p
		WHERE p.deleted_at IS NULL AND p.status = 'AKTIF' AND p.id <> ?
		  AND (
		        (?::text <> '' AND p.nik = ?::text)
		     OR (?::text <> '' AND p.bpjs_card_no = ?::text)
		     OR (p.birth_date = ?::date AND similarity(lower(p.full_name), ?::text) >= 0.5)
		     OR (?::text <> '' AND regexp_replace(coalesce(p.phone,''), '\D', '', 'g') = ?::text AND similarity(lower(p.full_name), ?::text) >= 0.4)
		  )
		ORDER BY same_nik DESC, same_bpjs DESC, name_sim DESC
		LIMIT ?`,
		nik, nik, bpjs, bpjs, birth.Format("2006-01-02"), req.Gender, req.Gender, phone, phone, name,
		req.ExceptID,
		nik, nik, bpjs, bpjs, birth.Format("2006-01-02"), name, phone, phone, name,
		limit).Scan(&rows).Error
	return rows, err
}

func (r *repository) GetMany(ctx context.Context, ids []int64) ([]Patient, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []Patient
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&rows).Error
	return rows, err
}

// InsertCandidates memindai pasangan duplikat (NIK sama, No. BPJS sama, atau tanggal lahir + jenis kelamin sama dengan
// kemiripan nama >= 0.6). patientID > 0 membatasi pemindaian pada pasangan yang melibatkan pasien tersebut.
func (r *repository) InsertCandidates(ctx context.Context, patientID int64) (int64, error) {
	base := `
		INSERT INTO patient_duplicate_candidates (patient_a_id, patient_b_id, similarity, match_reason)
		SELECT a.id, b.id, %s, %s
		FROM patients a
		JOIN patients b ON a.id < b.id AND %s
		WHERE a.deleted_at IS NULL AND b.deleted_at IS NULL AND a.status <> 'MERGED' AND b.status <> 'MERGED'
		  AND (?::bigint = 0 OR a.id = ?::bigint OR b.id = ?::bigint)
		ON CONFLICT (patient_a_id, patient_b_id) DO NOTHING`
	queries := []string{
		fmt.Sprintf(base, "100", "'NIK sama'", "a.nik IS NOT NULL AND a.nik = b.nik"),
		fmt.Sprintf(base, "95", "'No. BPJS sama'", "a.bpjs_card_no IS NOT NULL AND a.bpjs_card_no = b.bpjs_card_no"),
		fmt.Sprintf(base,
			"round((similarity(lower(a.full_name), lower(b.full_name)) * 100)::numeric, 2)",
			"'Nama mirip, tanggal lahir & jenis kelamin sama'",
			"a.birth_date = b.birth_date AND a.gender = b.gender AND similarity(lower(a.full_name), lower(b.full_name)) >= 0.6"),
	}
	var total int64
	for _, q := range queries {
		res := r.db.WithContext(ctx).Exec(q, patientID, patientID, patientID)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
	}
	return total, nil
}

func (r *repository) ListCandidates(ctx context.Context, status string, patientID int64, page, perPage int) ([]DuplicateCandidate, int64, error) {
	tx := r.db.WithContext(ctx).Model(&DuplicateCandidate{})
	if status != "" {
		tx = tx.Where("status = ?", status)
	}
	if patientID > 0 {
		tx = tx.Where("patient_a_id = ? OR patient_b_id = ?", patientID, patientID)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	var rows []DuplicateCandidate
	err := tx.Preload("PatientA", unscoped).Preload("PatientB", unscoped).
		Order("similarity DESC, created_at DESC").Limit(perPage).Offset((page - 1) * perPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) GetCandidate(ctx context.Context, id int64, lock bool) (*DuplicateCandidate, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var c DuplicateCandidate
	if err := tx.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) UpdateCandidate(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&DuplicateCandidate{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) MarkPairMerged(ctx context.Context, a, b, userID int64) error {
	lo, hi := a, b
	if lo > hi {
		lo, hi = hi, lo
	}
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO patient_duplicate_candidates (patient_a_id, patient_b_id, similarity, match_reason, status, reviewed_by, reviewed_at)
		VALUES (?, ?, 100, 'Merge manual', 'DI_MERGE', NULLIF(?, 0), now())
		ON CONFLICT (patient_a_id, patient_b_id)
		DO UPDATE SET status = 'DI_MERGE', reviewed_by = EXCLUDED.reviewed_by, reviewed_at = now(), updated_at = now()`,
		lo, hi, userID).Error
}

// ---------------------------------------------------------------- Merge

// PatientRefs mencari seluruh kolom patient_id / mother_patient_id / baby_patient_id (BIGINT) pada tabel biasa
// yang memiliki kolom id, sehingga merge mencakup modul yang ditambahkan di fase berikutnya secara otomatis.
func (r *repository) PatientRefs(ctx context.Context) ([]patientRef, error) {
	var rows []patientRef
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.table_name AS "table", c.column_name AS "column"
		FROM information_schema.columns c
		JOIN information_schema.tables t ON t.table_schema = c.table_schema AND t.table_name = c.table_name AND t.table_type = 'BASE TABLE'
		WHERE c.table_schema = current_schema()
		  AND c.column_name IN ('patient_id', 'mother_patient_id', 'baby_patient_id')
		  AND c.data_type = 'bigint'
		  AND EXISTS (SELECT 1 FROM information_schema.columns i
		              WHERE i.table_schema = c.table_schema AND i.table_name = c.table_name AND i.column_name = 'id')
		ORDER BY c.table_name, c.column_name`).Scan(&rows).Error
	return rows, err
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

func (r *repository) MoveRefs(ctx context.Context, ref patientRef, from, to int64) ([]int64, error) {
	var ids []int64
	q := fmt.Sprintf("UPDATE %s SET %s = ? WHERE %s = ? RETURNING id", quoteIdent(ref.Table), quoteIdent(ref.Column), quoteIdent(ref.Column))
	err := r.db.WithContext(ctx).Raw(q, to, from).Scan(&ids).Error
	return ids, err
}

func (r *repository) RevertRefs(ctx context.Context, ref patientRef, ids []int64, from, to int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	q := fmt.Sprintf("UPDATE %s SET %s = ? WHERE id IN ? AND %s = ?", quoteIdent(ref.Table), quoteIdent(ref.Column), quoteIdent(ref.Column))
	res := r.db.WithContext(ctx).Exec(q, to, ids, from)
	return res.RowsAffected, res.Error
}

func (r *repository) CreateMergeLog(ctx context.Context, m *MergeLog) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(m).Error
}

func (r *repository) GetMergeLog(ctx context.Context, id int64, lock bool) (*MergeLog, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var m MergeLog
	if err := tx.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *repository) ListMergeLogs(ctx context.Context, patientID int64, page, perPage int) ([]MergeLog, int64, error) {
	tx := r.db.WithContext(ctx).Model(&MergeLog{})
	if patientID > 0 {
		tx = tx.Where("source_patient_id = ? OR target_patient_id = ?", patientID, patientID)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	var rows []MergeLog
	err := tx.Preload("Source", unscoped).Preload("Target", unscoped).
		Order("merged_at DESC").Limit(perPage).Offset((page - 1) * perPage).Find(&rows).Error
	return rows, total, err
}

func (r *repository) UpdateMergeLog(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&MergeLog{}).Where("id = ?", id).Updates(fields).Error
}

// ---------------------------------------------------------------- Penjamin

func (r *repository) ListInsurances(ctx context.Context, patientID int64) ([]Insurance, error) {
	var rows []Insurance
	err := r.db.WithContext(ctx).Preload("Payer").Where("patient_id = ?", patientID).
		Order("is_primary DESC, is_active DESC, id").Find(&rows).Error
	return rows, err
}

func (r *repository) GetInsurance(ctx context.Context, patientID, id int64) (*Insurance, error) {
	var in Insurance
	if err := r.db.WithContext(ctx).Preload("Payer").Where("patient_id = ?", patientID).First(&in, id).Error; err != nil {
		return nil, err
	}
	return &in, nil
}

func (r *repository) CreateInsurance(ctx context.Context, in *Insurance) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(in).Error
}

func (r *repository) SaveInsurance(ctx context.Context, in *Insurance) error {
	return r.db.WithContext(ctx).Omit(clause.Associations, "created_at").Save(in).Error
}

func (r *repository) DeleteInsurance(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Insurance{}, id).Error
}

func (r *repository) ClearPrimaryInsurance(ctx context.Context, patientID, exceptID int64) error {
	return r.db.WithContext(ctx).Model(&Insurance{}).Where("patient_id = ? AND id <> ? AND is_primary", patientID, exceptID).
		Update("is_primary", false).Error
}

func (r *repository) GetPayer(ctx context.Context, id int64) (*Payer, error) {
	var p Payer
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) ListPayers(ctx context.Context, payerType string) ([]Payer, error) {
	tx := r.db.WithContext(ctx).Where("deleted_at IS NULL AND is_active")
	if payerType != "" {
		tx = tx.Where("payer_type = ?", payerType)
	}
	var rows []Payer
	err := tx.Order("CASE payer_type WHEN 'UMUM' THEN 0 WHEN 'BPJS' THEN 1 ELSE 2 END, name").Find(&rows).Error
	return rows, err
}

// ---------------------------------------------------------------- OCR

func (r *repository) AttachmentPath(ctx context.Context, id int64, ownerTable string, ownerID int64) (string, error) {
	var path string
	res := r.db.WithContext(ctx).Raw(
		"SELECT file_path FROM attachments WHERE id = ? AND owner_table = ? AND owner_id = ? AND deleted_at IS NULL",
		id, ownerTable, ownerID).Scan(&path)
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected == 0 {
		return "", gorm.ErrRecordNotFound
	}
	return path, nil
}

func (r *repository) CreateOCR(ctx context.Context, d *OCRDocument) error {
	return r.db.WithContext(ctx).Create(d).Error
}

func (r *repository) ListOCR(ctx context.Context, patientID int64) ([]OCRDocument, error) {
	var rows []OCRDocument
	err := r.db.WithContext(ctx).Where("patient_id = ?", patientID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

// ---------------------------------------------------------------- Gelang

func (r *repository) RegistrationBelongs(ctx context.Context, registrationID, patientID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("registrations").
		Where("id = ? AND patient_id = ? AND deleted_at IS NULL", registrationID, patientID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CountWristbands(ctx context.Context, patientID int64, registrationID *int64) (int64, error) {
	tx := r.db.WithContext(ctx).Model(&Wristband{}).Where("patient_id = ?", patientID)
	if registrationID != nil {
		tx = tx.Where("registration_id = ?", *registrationID)
	} else {
		tx = tx.Where("registration_id IS NULL")
	}
	var n int64
	err := tx.Count(&n).Error
	return n, err
}

func (r *repository) CreateWristband(ctx context.Context, w *Wristband) error {
	return r.db.WithContext(ctx).Create(w).Error
}

// ---------------------------------------------------------------- Riwayat kunjungan

func (r *repository) VisitHistory(ctx context.Context, patientID int64, page, perPage int) ([]VisitSummary, int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Table("registrations").
		Where("patient_id = ? AND deleted_at IS NULL", patientID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []VisitSummary
	err := r.db.WithContext(ctx).Raw(`
		SELECT r.id, r.registration_no, r.visit_type, r.registration_at, pl.name AS polyclinic,
		       NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS doctor,
		       py.name AS payer, r.status
		FROM registrations r
		LEFT JOIN polyclinics pl ON pl.id = r.polyclinic_id
		LEFT JOIN doctors d ON d.id = r.doctor_id
		LEFT JOIN employees e ON e.id = d.employee_id
		LEFT JOIN payers py ON py.id = r.payer_id
		WHERE r.patient_id = ? AND r.deleted_at IS NULL
		ORDER BY r.registration_at DESC
		LIMIT ? OFFSET ?`, patientID, perPage, (page-1)*perPage).Scan(&rows).Error
	return rows, total, err
}

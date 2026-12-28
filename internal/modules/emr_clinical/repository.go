package emr_clinical

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul emr_clinical.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	DB() *gorm.DB

	Worklist(ctx context.Context, q WorklistQuery) ([]WorklistItem, int64, error)
	WorklistItem(ctx context.Context, registrationID int64) (*WorklistItem, error)
	PatientExtras(ctx context.Context, patientID int64) (bloodType, allergySummary *string, err error)
	PreviousVisits(ctx context.Context, patientID, exceptRegistrationID int64) ([]PreviousVisit, error)
	PolyclinicTemplateCode(ctx context.Context, polyclinicID int64) (string, error)
	ActiveAdmission(ctx context.Context, registrationID int64) (*int64, error)

	Allergies(ctx context.Context, patientID int64) ([]AllergyRow, error)
	CreateAllergy(ctx context.Context, a *Allergy) error
	DeleteAllergy(ctx context.Context, patientID, id int64) (int64, error)

	Vitals(ctx context.Context, registrationID int64, limit int) ([]VitalRow, error)
	CreateVital(ctx context.Context, v *VitalSign) error

	Template(ctx context.Context, code string) (*Template, error)
	Templates(ctx context.Context) ([]TemplateRow, error)
	Assessments(ctx context.Context, registrationID int64) ([]AssessmentRow, error)
	AssessmentByTemplate(ctx context.Context, registrationID, templateID int64, lock bool) (*Assessment, error)
	SaveAssessment(ctx context.Context, a *Assessment) error

	CPPTs(ctx context.Context, registrationID int64, entryType string) ([]CPPTRow, error)
	CPPTRow(ctx context.Context, id int64) (*CPPTRow, error)
	GetCPPT(ctx context.Context, id int64, lock bool) (*CPPT, error)
	SaveCPPT(ctx context.Context, c *CPPT) error

	CreateSupervision(ctx context.Context, s *Supervision) error
	Supervisions(ctx context.Context, supervisorID int64, status string, page, perPage int) ([]SupervisionRow, int64, error)
	SupervisionRow(ctx context.Context, id int64) (*SupervisionRow, error)
	GetSupervision(ctx context.Context, id int64, lock bool) (*Supervision, error)
	UpdateSupervision(ctx context.Context, id int64, fields map[string]any) error
	PendingSupervisionFor(ctx context.Context, cpptID, rxID *int64) (*Supervision, error)

	Diagnoses(ctx context.Context, registrationID int64) ([]DiagnosisRow, error)
	CreateDiagnosis(ctx context.Context, d *Diagnosis) error
	DeleteDiagnosis(ctx context.Context, registrationID, id int64) (int64, error)
	HasPrimary(ctx context.Context, registrationID int64, exceptID int64) (bool, error)
	ICD10(ctx context.Context, search string, limit int) ([]CodeRow, error)
	ICD9(ctx context.Context, search string, limit int) ([]CodeRow, error)
	CodeExists(ctx context.Context, table string, id int64) (bool, error)
	PatientHadDiagnosis(ctx context.Context, patientID, icdID, exceptRegistrationID int64) (bool, error)

	Procedures(ctx context.Context, registrationID int64) ([]ProcedureRow, error)
	CreateProcedure(ctx context.Context, p *Procedure) error
	CancelProcedure(ctx context.Context, registrationID, id int64) (int64, error)

	Odontogram(ctx context.Context, patientID int64) ([]OdontogramRow, error)
	UpsertOdontogram(ctx context.Context, o *Odontogram) error
	Refraction(ctx context.Context, registrationID int64) (*Refraction, error)
	SaveRefraction(ctx context.Context, r *Refraction) error
	Growth(ctx context.Context, patientID int64) ([]GrowthRow, error)
	CreateGrowth(ctx context.Context, g *Growth) error
	Partograph(ctx context.Context, registrationID int64) ([]Partograph, error)
	CreatePartograph(ctx context.Context, p *Partograph) error

	Consults(ctx context.Context, registrationID int64, toDoctorID int64, toPolyclinicID int64, status string) ([]ConsultRow, error)
	CreateConsult(ctx context.Context, c *Consult) error
	GetConsult(ctx context.Context, id int64, lock bool) (*Consult, error)
	UpdateConsult(ctx context.Context, id int64, fields map[string]any) error

	Letters(ctx context.Context, registrationID int64) ([]LetterRow, error)
	CreateLetter(ctx context.Context, l *Letter) error
	CreateReminder(ctx context.Context, patientID, registrationID int64, polyclinicID, doctorID *int64, controlDate, remindAt time.Time) error

	Drugs(ctx context.Context, search string, limit int) ([]DrugRow, error)
	DrugsByID(ctx context.Context, ids []int64) ([]DrugRow, error)
	DrugAllergies(ctx context.Context, patientID int64) ([]AllergyRow, error)
	Interactions(ctx context.Context, ids []int64) ([]struct {
		ADrug, BDrug, Severity, Description string
		Management                          *string
	}, error)
	DepotByType(ctx context.Context, depotType string) (*int64, error)
	CreatePrescription(ctx context.Context, p *Prescription, items []PrescriptionItem) error
	Prescriptions(ctx context.Context, registrationID int64) ([]RxRow, error)
	RxRow(ctx context.Context, id int64) (*RxRow, error)
	GetPrescription(ctx context.Context, id int64, lock bool) (*Prescription, error)
	UpdatePrescription(ctx context.Context, id int64, fields map[string]any) error
	CountActiveRx(ctx context.Context, registrationID int64) (int64, error)

	GetResume(ctx context.Context, registrationID int64, lock bool) (*Resume, error)
	ResumeRow(ctx context.Context, registrationID int64) (*ResumeRow, error)
	SaveResume(ctx context.Context, r *Resume) error

	UpdateRegistration(ctx context.Context, id int64, fields map[string]any) error
	OpenTicket(ctx context.Context, registrationID int64, stage string) (*struct {
		ID, ClusterID int64
		Priority      int16
		PolyclinicID  *int64
		DoctorID      *int64
	}, error)
	FinishTicket(ctx context.Context, id int64) error
	HasVitalToday(ctx context.Context, registrationID int64) (bool, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }
func (r *repository) DB() *gorm.DB                  { return r.db }

func empName(alias string) string {
	return "NULLIF(trim(concat_ws(' ', " + alias + ".front_title, " + alias + ".full_name, " + alias + ".back_title)), '')"
}

// ---------------------------------------------------------------- Worklist

func (r *repository) worklistBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("registrations rg").
		Select(`rg.id AS registration_id, rg.registration_no, rg.registration_at, rg.visit_type, rg.status,
			p.id AS patient_id, p.medical_record_no, p.full_name AS patient_name, p.gender, p.birth_date,
			rg.polyclinic_id, pl.name AS polyclinic_name, rg.doctor_id, ` + empName("de") + ` AS doctor_name, py.name AS payer_name,
			qt.id AS ticket_id, qt.ticket_no, qt.status AS ticket_status, qt.stage AS ticket_stage, qt.priority,
			tr.color AS triage_color, ad.id AS admission_id, bd.bed_code, wd.name AS ward_name,
			(SELECT count(*) FROM patient_allergies pa WHERE pa.patient_id = p.id AND pa.deleted_at IS NULL) AS allergy_count,
			(SELECT count(*) FROM cppt_entries c WHERE c.registration_id = rg.id AND c.status = 'DRAFT' AND c.deleted_at IS NULL) AS draft_count,
			(SELECT max(v.measured_at) FROM vital_signs v WHERE v.registration_id = rg.id AND v.deleted_at IS NULL) AS last_vital_at`).
		Joins("JOIN patients p ON p.id = rg.patient_id").
		Joins("JOIN payers py ON py.id = rg.payer_id").
		Joins("LEFT JOIN polyclinics pl ON pl.id = rg.polyclinic_id").
		Joins("LEFT JOIN doctors d ON d.id = rg.doctor_id").
		Joins("LEFT JOIN employees de ON de.id = d.employee_id").
		Joins(`LEFT JOIN LATERAL (SELECT t.id, t.ticket_no, t.status, t.stage, t.priority FROM queue_tickets t
			WHERE t.registration_id = rg.id AND t.status IN ('MENUNGGU','DIPANGGIL','DILAYANI','DILEWATI')
			ORDER BY t.id DESC LIMIT 1) qt ON TRUE`).
		Joins("LEFT JOIN triage_records tr ON tr.registration_id = rg.id AND tr.deleted_at IS NULL").
		Joins("LEFT JOIN admissions ad ON ad.registration_id = rg.id AND ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG')").
		Joins("LEFT JOIN bed_assignments ba ON ba.admission_id = ad.id AND ba.end_at IS NULL").
		Joins("LEFT JOIN beds bd ON bd.id = ba.bed_id").
		Joins("LEFT JOIN wards wd ON wd.id = bd.ward_id").
		Where("rg.deleted_at IS NULL AND rg.status <> 'BATAL'")
}

func (r *repository) Worklist(ctx context.Context, q WorklistQuery) ([]WorklistItem, int64, error) {
	tx := r.worklistBase(ctx)
	day := q.Date.Format("2006-01-02")
	switch q.Mode {
	case "NURSE":
		tx = tx.Where("rg.visit_type = 'RAWAT_JALAN' AND rg.registration_at >= ?::date AND rg.registration_at < (?::date + 1)", day, day).
			Where("rg.status IN ('TERDAFTAR','MENUNGGU_PERAWAT','DIPERIKSA_PERAWAT')")
	case "DOKTER":
		tx = tx.Where("rg.visit_type IN ('RAWAT_JALAN','HEMODIALISIS','KEMOTERAPI','MCU') AND rg.registration_at >= ?::date AND rg.registration_at < (?::date + 1)", day, day).
			Where("rg.status NOT IN ('PULANG','DIRAWAT')")
	case "RANAP":
		tx = tx.Where("rg.visit_type = 'RAWAT_INAP' AND ad.id IS NOT NULL")
		if q.WardID > 0 {
			tx = tx.Where("wd.id = ?", q.WardID)
		}
	default:
		tx = tx.Where("rg.registration_at >= ?::date AND rg.registration_at < (?::date + 1)", day, day)
	}
	if q.PolyclinicID > 0 {
		tx = tx.Where("rg.polyclinic_id = ?", q.PolyclinicID)
	}
	if q.DoctorID > 0 {
		tx = tx.Where("rg.doctor_id = ?", q.DoctorID)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(rg.registration_no) LIKE ? OR lower(coalesce(bd.bed_code,'')) LIKE ?", like, like, like, like)
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []WorklistItem
	order := "coalesce(qt.priority,0) DESC, rg.registration_at"
	if q.Mode == "RANAP" {
		order = "wd.name, bd.bed_code"
	}
	err := tx.Order(order).Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) WorklistItem(ctx context.Context, registrationID int64) (*WorklistItem, error) {
	var rows []WorklistItem
	if err := r.worklistBase(ctx).Where("rg.id = ?", registrationID).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) PatientExtras(ctx context.Context, patientID int64) (*string, *string, error) {
	var rows []struct{ BloodType, AllergySummary *string }
	err := r.db.WithContext(ctx).Raw(`SELECT CASE WHEN blood_type IS NULL THEN NULL ELSE blood_type || coalesce(rhesus,'') END AS blood_type,
		allergy_summary FROM patients WHERE id = ?`, patientID).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, nil, err
	}
	return rows[0].BloodType, rows[0].AllergySummary, nil
}

func (r *repository) PreviousVisits(ctx context.Context, patientID, except int64) ([]PreviousVisit, error) {
	var rows []PreviousVisit
	err := r.db.WithContext(ctx).Raw(`
		SELECT rg.id AS registration_id, rg.registration_no, rg.registration_at, rg.visit_type, pl.name AS polyclinic,
		       `+empName("e")+` AS doctor,
		       (SELECT i.code || ' ' || coalesce(i.name_id, i.name_en) FROM diagnoses dg JOIN icd10_codes i ON i.id = dg.icd10_id
		         WHERE dg.registration_id = rg.id AND dg.deleted_at IS NULL ORDER BY (dg.diagnosis_type = 'PRIMER') DESC, dg.id LIMIT 1) AS diagnosis
		FROM registrations rg
		LEFT JOIN polyclinics pl ON pl.id = rg.polyclinic_id
		LEFT JOIN doctors d ON d.id = rg.doctor_id
		LEFT JOIN employees e ON e.id = d.employee_id
		WHERE rg.patient_id = ? AND rg.id <> ? AND rg.deleted_at IS NULL AND rg.status <> 'BATAL'
		ORDER BY rg.registration_at DESC LIMIT 10`, patientID, except).Scan(&rows).Error
	return rows, err
}

func (r *repository) PolyclinicTemplateCode(ctx context.Context, polyclinicID int64) (string, error) {
	var code *string
	err := r.db.WithContext(ctx).Raw(`SELECT coalesce(p.assessment_template_code, pp.assessment_template_code)
		FROM polyclinics p LEFT JOIN polyclinics pp ON pp.id = p.parent_id WHERE p.id = ?`, polyclinicID).Scan(&code).Error
	if err != nil || code == nil {
		return "", err
	}
	return *code, nil
}

func (r *repository) ActiveAdmission(ctx context.Context, registrationID int64) (*int64, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Raw(`SELECT id FROM admissions WHERE registration_id = ? AND deleted_at IS NULL AND status <> 'BATAL' ORDER BY id DESC LIMIT 1`,
		registrationID).Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return &ids[0], nil
}

// ---------------------------------------------------------------- Alergi

func (r *repository) Allergies(ctx context.Context, patientID int64) ([]AllergyRow, error) {
	var rows []AllergyRow
	err := r.db.WithContext(ctx).Table("patient_allergies").
		Select("id, allergen_type, drug_id, allergen_name, reaction, severity").
		Where("patient_id = ? AND deleted_at IS NULL", patientID).Order("id").Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateAllergy(ctx context.Context, a *Allergy) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *repository) DeleteAllergy(ctx context.Context, patientID, id int64) (int64, error) {
	res := r.db.WithContext(ctx).Where("patient_id = ?", patientID).Delete(&Allergy{}, id)
	return res.RowsAffected, res.Error
}

// ---------------------------------------------------------------- Tanda vital

func (r *repository) Vitals(ctx context.Context, registrationID int64, limit int) ([]VitalRow, error) {
	var rows []VitalRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT v.id, v.measured_at, v.systolic, v.diastolic, v.heart_rate, v.respiratory_rate, v.temperature_c, v.spo2,
		       v.gcs_eye, v.gcs_verbal, v.gcs_motor, v.pain_score, v.weight_kg, v.height_cm, v.blood_glucose,
		       CASE WHEN v.weight_kg > 0 AND v.height_cm > 0 THEN round(v.weight_kg / ((v.height_cm/100) ^ 2), 2) END AS bmi,
		       CASE WHEN v.gcs_eye IS NOT NULL AND v.gcs_verbal IS NOT NULL AND v.gcs_motor IS NOT NULL THEN v.gcs_eye + v.gcs_verbal + v.gcs_motor END AS gcs_total,
		       `+empName("e")+` AS measured_by_name
		FROM vital_signs v LEFT JOIN employees e ON e.id = v.measured_by
		WHERE v.registration_id = ? AND v.deleted_at IS NULL
		ORDER BY v.measured_at DESC LIMIT ?`, registrationID, limit).Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateVital(ctx context.Context, v *VitalSign) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *repository) HasVitalToday(ctx context.Context, registrationID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&VitalSign{}).Where("registration_id = ? AND measured_at >= CURRENT_DATE", registrationID).Count(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------- Asesmen

func (r *repository) Template(ctx context.Context, code string) (*Template, error) {
	var t Template
	err := r.db.WithContext(ctx).Where("code = ? AND is_active", code).Order("version DESC").First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *repository) Templates(ctx context.Context) ([]TemplateRow, error) {
	var rows []TemplateRow
	err := r.db.WithContext(ctx).Raw(`SELECT DISTINCT ON (code) id, code, name, assessor_type, version, form_schema
		FROM assessment_templates WHERE is_active AND deleted_at IS NULL ORDER BY code, version DESC`).Scan(&rows).Error
	return rows, err
}

func (r *repository) Assessments(ctx context.Context, registrationID int64) ([]AssessmentRow, error) {
	var rows []AssessmentRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT a.id, a.template_id, t.code AS template_code, t.name AS template_name, a.assessor_type, `+empName("e")+` AS assessor_name,
		       a.assessed_at, a.data, a.status, a.signed_at
		FROM assessments a JOIN assessment_templates t ON t.id = a.template_id
		LEFT JOIN employees e ON e.id = a.assessor_id
		WHERE a.registration_id = ? AND a.deleted_at IS NULL ORDER BY a.assessed_at`, registrationID).Scan(&rows).Error
	return rows, err
}

func (r *repository) AssessmentByTemplate(ctx context.Context, registrationID, templateID int64, lock bool) (*Assessment, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var a Assessment
	err := tx.Where("registration_id = ? AND template_id = ? AND status <> 'DIKOREKSI'", registrationID, templateID).Order("id DESC").First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) SaveAssessment(ctx context.Context, a *Assessment) error {
	if a.ID == 0 {
		return r.db.WithContext(ctx).Create(a).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(a).Error
}

// ---------------------------------------------------------------- CPPT

func cpptQuery() string {
	return "SELECT c.id, c.registration_id, c.entry_at, c.entry_type, c.author_id, " + empName("ea") + " AS author_name, c.profession," +
		" c.subjective, c.objective, c.assessment, c.plan, c.instruction, c.status, " + empName("ev") + " AS verified_by_name, c.verified_at, c.signed_at, c.signature_hash" +
		" FROM cppt_entries c JOIN employees ea ON ea.id = c.author_id LEFT JOIN employees ev ON ev.id = c.verified_by"
}

func (r *repository) CPPTs(ctx context.Context, registrationID int64, entryType string) ([]CPPTRow, error) {
	var rows []CPPTRow
	q := cpptQuery() + " WHERE c.registration_id = ? AND c.deleted_at IS NULL"
	args := []any{registrationID}
	if entryType != "" {
		q += " AND c.entry_type = ?"
		args = append(args, entryType)
	}
	err := r.db.WithContext(ctx).Raw(q+" ORDER BY c.entry_at DESC, c.id DESC", args...).Scan(&rows).Error
	return rows, err
}

func (r *repository) CPPTRow(ctx context.Context, id int64) (*CPPTRow, error) {
	var rows []CPPTRow
	if err := r.db.WithContext(ctx).Raw(cpptQuery()+" WHERE c.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetCPPT(ctx context.Context, id int64, lock bool) (*CPPT, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var c CPPT
	if err := tx.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) SaveCPPT(ctx context.Context, c *CPPT) error {
	if c.ID == 0 {
		return r.db.WithContext(ctx).Create(c).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(c).Error
}

// ---------------------------------------------------------------- Supervisi

func (r *repository) CreateSupervision(ctx context.Context, s *Supervision) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *repository) SupervisionRow(ctx context.Context, id int64) (*SupervisionRow, error) {
	var rows []SupervisionRow
	if err := r.supervisionBase(ctx).Where("s.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) Supervisions(ctx context.Context, supervisorID int64, status string, page, perPage int) ([]SupervisionRow, int64, error) {
	tx := r.supervisionBase(ctx)
	if supervisorID > 0 {
		tx = tx.Where("s.supervisor_id = ?", supervisorID)
	}
	if status != "" {
		tx = tx.Where("s.status = ?", status)
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []SupervisionRow
	err := tx.Order("s.created_at").Limit(perPage).Offset((page - 1) * perPage).Scan(&rows).Error
	return rows, total, err
}

func (r *repository) supervisionBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("trainee_supervisions s").
		Select(`s.id, s.registration_id, rg.registration_no, p.full_name AS patient_name, p.medical_record_no,
			` + empName("et") + ` AS trainee_name, s.supervisor_id, ` + empName("es") + ` AS supervisor_name, s.scope, s.status, s.supervisor_notes,
			s.cppt_entry_id, s.prescription_id, s.created_at, s.verified_at`).
		Joins("JOIN registrations rg ON rg.id = s.registration_id").
		Joins("JOIN patients p ON p.id = rg.patient_id").
		Joins("JOIN employees et ON et.id = s.trainee_id").
		Joins("JOIN doctors d ON d.id = s.supervisor_id").
		Joins("JOIN employees es ON es.id = d.employee_id")
}

func (r *repository) GetSupervision(ctx context.Context, id int64, lock bool) (*Supervision, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var s Supervision
	if err := tx.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) UpdateSupervision(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Supervision{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) PendingSupervisionFor(ctx context.Context, cpptID, rxID *int64) (*Supervision, error) {
	tx := r.db.WithContext(ctx).Where("status IN ('MENUNGGU','REVISI')")
	if cpptID != nil {
		tx = tx.Where("cppt_entry_id = ?", *cpptID)
	}
	if rxID != nil {
		tx = tx.Where("prescription_id = ?", *rxID)
	}
	var s Supervision
	if err := tx.Order("id DESC").First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// ---------------------------------------------------------------- Diagnosis & tindakan

func (r *repository) Diagnoses(ctx context.Context, registrationID int64) ([]DiagnosisRow, error) {
	var rows []DiagnosisRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT dg.id, dg.icd10_id, i.code, coalesce(i.name_id, i.name_en) AS name, dg.diagnosis_type, dg.case_type, dg.notes,
		       `+empName("e")+` AS diagnosed_by, dg.diagnosed_at
		FROM diagnoses dg JOIN icd10_codes i ON i.id = dg.icd10_id LEFT JOIN employees e ON e.id = dg.diagnosed_by
		WHERE dg.registration_id = ? AND dg.deleted_at IS NULL
		ORDER BY (dg.diagnosis_type = 'PRIMER') DESC, dg.id`, registrationID).Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateDiagnosis(ctx context.Context, d *Diagnosis) error {
	return r.db.WithContext(ctx).Create(d).Error
}

func (r *repository) DeleteDiagnosis(ctx context.Context, registrationID, id int64) (int64, error) {
	res := r.db.WithContext(ctx).Where("registration_id = ?", registrationID).Delete(&Diagnosis{}, id)
	return res.RowsAffected, res.Error
}

func (r *repository) HasPrimary(ctx context.Context, registrationID, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Diagnosis{}).Where("registration_id = ? AND diagnosis_type = 'PRIMER' AND id <> ?", registrationID, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) codes(ctx context.Context, table, search string, limit int) ([]CodeRow, error) {
	tx := r.db.WithContext(ctx).Table(table).Select("id, code, name_en, name_id").Where("is_active")
	if search != "" {
		like := response.LikePattern(search)
		prefix := response.EscapeLike(search) + "%"
		tx = tx.Where("code ILIKE ? OR lower(name_en) LIKE ? OR lower(coalesce(name_id,'')) LIKE ?", prefix, like, like).
			Order(clause.Expr{SQL: "(code ILIKE ?) DESC, code", Vars: []any{prefix}})
	} else {
		tx = tx.Order("code")
	}
	var rows []CodeRow
	err := tx.Limit(limit).Scan(&rows).Error
	return rows, err
}

func (r *repository) ICD10(ctx context.Context, search string, limit int) ([]CodeRow, error) {
	return r.codes(ctx, "icd10_codes", search, limit)
}

func (r *repository) ICD9(ctx context.Context, search string, limit int) ([]CodeRow, error) {
	return r.codes(ctx, "icd9cm_codes", search, limit)
}

func (r *repository) CodeExists(ctx context.Context, table string, id int64) (bool, error) {
	if table != "icd10_codes" && table != "icd9cm_codes" {
		return false, nil
	}
	var n int64
	err := r.db.WithContext(ctx).Table(table).Where("id = ? AND is_active", id).Count(&n).Error
	return n > 0, err
}

func (r *repository) PatientHadDiagnosis(ctx context.Context, patientID, icdID, except int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Diagnosis{}).Where("patient_id = ? AND icd10_id = ? AND registration_id <> ?", patientID, icdID, except).Count(&n).Error
	return n > 0, err
}

func (r *repository) Procedures(ctx context.Context, registrationID int64) ([]ProcedureRow, error) {
	var rows []ProcedureRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT mp.id, mp.icd9cm_id, i.code, coalesce(i.name_id, i.name_en) AS name, mp.performed_at, `+empName("e")+` AS performed_by,
		       mp.quantity, mp.is_cito, mp.findings, mp.notes, mp.status
		FROM medical_procedures mp LEFT JOIN icd9cm_codes i ON i.id = mp.icd9cm_id LEFT JOIN employees e ON e.id = mp.performed_by
		WHERE mp.registration_id = ? AND mp.deleted_at IS NULL ORDER BY mp.performed_at`, registrationID).Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateProcedure(ctx context.Context, p *Procedure) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *repository) CancelProcedure(ctx context.Context, registrationID, id int64) (int64, error) {
	res := r.db.WithContext(ctx).Model(&Procedure{}).Where("id = ? AND registration_id = ? AND status <> 'BATAL'", id, registrationID).Update("status", "BATAL")
	return res.RowsAffected, res.Error
}

// ---------------------------------------------------------------- Widget spesialistik

func (r *repository) Odontogram(ctx context.Context, patientID int64) ([]OdontogramRow, error) {
	var rows []OdontogramRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (tooth_number, coalesce(surface,'WHOLE')) id, registration_id, tooth_number, surface, condition_code,
		       treatment_planned, treatment_done, notes, updated_at
		FROM odontogram_records WHERE patient_id = ? AND deleted_at IS NULL
		ORDER BY tooth_number, coalesce(surface,'WHOLE'), updated_at DESC, id DESC`, patientID).Scan(&rows).Error
	return rows, err
}

// UpsertOdontogram: satu baris per (kunjungan, gigi, permukaan); riwayat kunjungan lama dipertahankan.
func (r *repository) UpsertOdontogram(ctx context.Context, o *Odontogram) error {
	var existing Odontogram
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("registration_id = ? AND tooth_number = ? AND coalesce(surface,'WHOLE') = coalesce(?,'WHOLE')", o.RegistrationID, o.ToothNumber, o.Surface).
		First(&existing).Error
	if err == nil {
		o.ID, o.CreatedAt = existing.ID, existing.CreatedAt
		return r.db.WithContext(ctx).Omit("created_at").Save(o).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *repository) Refraction(ctx context.Context, registrationID int64) (*Refraction, error) {
	var x Refraction
	if err := r.db.WithContext(ctx).Where("registration_id = ?", registrationID).Order("id DESC").First(&x).Error; err != nil {
		return nil, err
	}
	return &x, nil
}

func (r *repository) SaveRefraction(ctx context.Context, x *Refraction) error {
	if x.ID == 0 {
		return r.db.WithContext(ctx).Create(x).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(x).Error
}

func (r *repository) Growth(ctx context.Context, patientID int64) ([]GrowthRow, error) {
	var rows []GrowthRow
	err := r.db.WithContext(ctx).Table("growth_measurements").
		Select("id, measured_at, age_months, weight_kg, length_height_cm, head_circumference_cm, bmi, z_weight_for_age, z_height_for_age, z_weight_for_height, reference_standard, nutrition_status").
		Where("patient_id = ? AND deleted_at IS NULL", patientID).Order("measured_at, id").Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateGrowth(ctx context.Context, g *Growth) error {
	return r.db.WithContext(ctx).Create(g).Error
}

func (r *repository) Partograph(ctx context.Context, registrationID int64) ([]Partograph, error) {
	var rows []Partograph
	err := r.db.WithContext(ctx).Where("registration_id = ?", registrationID).Order("observed_at").Find(&rows).Error
	return rows, err
}

func (r *repository) CreatePartograph(ctx context.Context, p *Partograph) error {
	return r.db.WithContext(ctx).Create(p).Error
}

// ---------------------------------------------------------------- Konsul & surat

func (r *repository) Consults(ctx context.Context, registrationID, toDoctorID, toPolyclinicID int64, status string) ([]ConsultRow, error) {
	tx := r.db.WithContext(ctx).Table("internal_consults c").
		Select(`c.id, c.registration_id, rg.registration_no, p.full_name AS patient_name, p.medical_record_no, ` + empName("ef") + ` AS from_doctor_name,
			pl.name AS to_polyclinic, c.to_doctor_id, ` + empName("et") + ` AS to_doctor_name, c.urgency, c.reason, c.answer, c.status, c.requested_at, c.answered_at`).
		Joins("JOIN registrations rg ON rg.id = c.registration_id").
		Joins("JOIN patients p ON p.id = c.patient_id").
		Joins("JOIN doctors df ON df.id = c.from_doctor_id").
		Joins("JOIN employees ef ON ef.id = df.employee_id").
		Joins("LEFT JOIN polyclinics pl ON pl.id = c.to_polyclinic_id").
		Joins("LEFT JOIN doctors dt ON dt.id = c.to_doctor_id").
		Joins("LEFT JOIN employees et ON et.id = dt.employee_id")
	if registrationID > 0 {
		tx = tx.Where("c.registration_id = ?", registrationID)
	}
	if toDoctorID > 0 || toPolyclinicID > 0 {
		tx = tx.Where("c.to_doctor_id = ? OR (c.to_doctor_id IS NULL AND c.to_polyclinic_id = ?)", toDoctorID, toPolyclinicID)
	}
	if status != "" {
		tx = tx.Where("c.status = ?", status)
	}
	var rows []ConsultRow
	err := tx.Order("c.requested_at DESC").Limit(100).Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateConsult(ctx context.Context, c *Consult) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *repository) GetConsult(ctx context.Context, id int64, lock bool) (*Consult, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var c Consult
	if err := tx.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) UpdateConsult(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Consult{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) Letters(ctx context.Context, registrationID int64) ([]LetterRow, error) {
	var rows []LetterRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT l.id, l.letter_type, l.letter_no, l.bpjs_letter_no, l.letter_date, l.planned_date, pl.name AS polyclinic,
		       `+empName("e")+` AS doctor, l.diagnosis_text, l.notes, l.status
		FROM control_letters l LEFT JOIN polyclinics pl ON pl.id = l.polyclinic_id
		LEFT JOIN doctors d ON d.id = l.doctor_id LEFT JOIN employees e ON e.id = d.employee_id
		WHERE l.registration_id = ? AND l.deleted_at IS NULL ORDER BY l.id DESC`, registrationID).Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateLetter(ctx context.Context, l *Letter) error {
	return r.db.WithContext(ctx).Create(l).Error
}

func (r *repository) CreateReminder(ctx context.Context, patientID, registrationID int64, polyclinicID, doctorID *int64, controlDate, remindAt time.Time) error {
	return r.db.WithContext(ctx).Exec(`INSERT INTO control_reminders (patient_id, registration_id, polyclinic_id, doctor_id, control_date, remind_at, channel)
		VALUES (?, ?, ?, ?, ?, ?, 'WHATSAPP')`, patientID, registrationID, polyclinicID, doctorID, controlDate.Format("2006-01-02"), remindAt).Error
}

// ---------------------------------------------------------------- e-Resep

const drugCols = "id, code, name, generic_name, dosage_form, strength_value, strength_unit, base_unit, formulary_type, drug_class, is_high_alert, is_lasa, selling_price"

func (r *repository) Drugs(ctx context.Context, search string, limit int) ([]DrugRow, error) {
	tx := r.db.WithContext(ctx).Table("drug_items").Select(drugCols).Where("deleted_at IS NULL AND is_active AND item_category = 'OBAT'")
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(name) LIKE ? OR lower(coalesce(generic_name,'')) LIKE ? OR lower(code) LIKE ?", like, like, like)
	}
	var rows []DrugRow
	err := tx.Order("name").Limit(limit).Scan(&rows).Error
	return rows, err
}

func (r *repository) DrugsByID(ctx context.Context, ids []int64) ([]DrugRow, error) {
	var rows []DrugRow
	err := r.db.WithContext(ctx).Table("drug_items").Select(drugCols).Where("id IN ? AND deleted_at IS NULL AND is_active", ids).Scan(&rows).Error
	return rows, err
}

func (r *repository) DrugAllergies(ctx context.Context, patientID int64) ([]AllergyRow, error) {
	var rows []AllergyRow
	err := r.db.WithContext(ctx).Table("patient_allergies").Select("id, allergen_type, drug_id, allergen_name, reaction, severity").
		Where("patient_id = ? AND deleted_at IS NULL AND allergen_type = 'OBAT'", patientID).Scan(&rows).Error
	return rows, err
}

func (r *repository) Interactions(ctx context.Context, ids []int64) ([]struct {
	ADrug, BDrug, Severity, Description string
	Management                          *string
}, error) {
	var rows []struct {
		ADrug, BDrug, Severity, Description string
		Management                          *string
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT a.name AS a_drug, b.name AS b_drug, x.severity, x.description, x.management
		FROM drug_interactions x JOIN drug_items a ON a.id = x.drug_a_id JOIN drug_items b ON b.id = x.drug_b_id
		WHERE x.drug_a_id IN ? AND x.drug_b_id IN ?`, ids, ids).Scan(&rows).Error
	return rows, err
}

func (r *repository) DepotByType(ctx context.Context, depotType string) (*int64, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Raw("SELECT id FROM pharmacy_depots WHERE depot_type = ? AND is_active ORDER BY id LIMIT 1", depotType).Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return &ids[0], nil
}

func (r *repository) CreatePrescription(ctx context.Context, p *Prescription, items []PrescriptionItem) error {
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		return err
	}
	for i := range items {
		items[i].PrescriptionID = p.ID
	}
	return r.db.WithContext(ctx).Create(&items).Error
}

func rxQuery() string {
	return "SELECT rx.id, rx.rx_no, rx.registration_id, rx.rx_type, rx.is_cito, " + empName("e") + " AS doctor_name, rx.status, rx.prescribed_at, rx.notes," +
		" coalesce(rx.cdss_alerts, '[]'::jsonb) AS cdss_alerts, rx.cdss_override_reason" +
		" FROM prescriptions rx JOIN doctors d ON d.id = rx.doctor_id JOIN employees e ON e.id = d.employee_id"
}

func (r *repository) rxItems(ctx context.Context, ids []int64) (map[int64][]RxItemRow, error) {
	out := map[int64][]RxItemRow{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		PrescriptionID int64
		RxItemRow
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT pi.prescription_id, pi.id, pi.drug_id, di.name AS drug_name, di.base_unit, pi.qty, pi.dose_value, pi.dose_unit, pi.frequency,
		       pi.route, pi.duration_days, pi.instruction, pi.is_prn, di.is_high_alert, pi.status
		FROM prescription_items pi JOIN drug_items di ON di.id = pi.drug_id
		WHERE pi.prescription_id IN ? AND pi.compound_id IS NULL ORDER BY pi.id`, ids).Scan(&rows).Error
	for _, x := range rows {
		out[x.PrescriptionID] = append(out[x.PrescriptionID], x.RxItemRow)
	}
	return out, err
}

func (r *repository) Prescriptions(ctx context.Context, registrationID int64) ([]RxRow, error) {
	var rows []RxRow
	if err := r.db.WithContext(ctx).Raw(rxQuery()+" WHERE rx.registration_id = ? AND rx.deleted_at IS NULL ORDER BY rx.prescribed_at DESC", registrationID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}
	items, err := r.rxItems(ctx, ids)
	for i := range rows {
		rows[i].Items = items[rows[i].ID]
		if rows[i].Items == nil {
			rows[i].Items = []RxItemRow{}
		}
	}
	return rows, err
}

func (r *repository) RxRow(ctx context.Context, id int64) (*RxRow, error) {
	var rows []RxRow
	if err := r.db.WithContext(ctx).Raw(rxQuery()+" WHERE rx.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	items, err := r.rxItems(ctx, []int64{id})
	rows[0].Items = items[id]
	return &rows[0], err
}

func (r *repository) GetPrescription(ctx context.Context, id int64, lock bool) (*Prescription, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var p Prescription
	if err := tx.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) UpdatePrescription(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Prescription{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) CountActiveRx(ctx context.Context, registrationID int64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Prescription{}).Where("registration_id = ? AND status NOT IN ('BATAL','DRAFT')", registrationID).Count(&n).Error
	return n, err
}

// ---------------------------------------------------------------- Resume medis

func (r *repository) GetResume(ctx context.Context, registrationID int64, lock bool) (*Resume, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var x Resume
	if err := tx.Where("registration_id = ?", registrationID).First(&x).Error; err != nil {
		return nil, err
	}
	return &x, nil
}

func (r *repository) ResumeRow(ctx context.Context, registrationID int64) (*ResumeRow, error) {
	var rows []ResumeRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT m.id, m.registration_id, m.admission_id, `+empName("e")+` AS dpjp_name, m.anamnesis_summary, m.physical_findings, m.supporting_results,
		       m.therapy_given, m.hospital_course, m.discharge_condition, m.discharge_medications, m.follow_up_plan, m.patient_education,
		       m.status, m.signed_at, m.signature_hash
		FROM medical_resumes m LEFT JOIN doctors d ON d.id = m.dpjp_id LEFT JOIN employees e ON e.id = d.employee_id
		WHERE m.registration_id = ? AND m.deleted_at IS NULL`, registrationID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) SaveResume(ctx context.Context, x *Resume) error {
	if x.ID == 0 {
		return r.db.WithContext(ctx).Create(x).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(x).Error
}

// ---------------------------------------------------------------- Registrasi & antrean

func (r *repository) UpdateRegistration(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Table("registrations").Where("id = ?", id).Updates(fields).Error
}

func (r *repository) OpenTicket(ctx context.Context, registrationID int64, stage string) (*struct {
	ID, ClusterID int64
	Priority      int16
	PolyclinicID  *int64
	DoctorID      *int64
}, error) {
	var rows []struct {
		ID, ClusterID int64
		Priority      int16
		PolyclinicID  *int64
		DoctorID      *int64
	}
	err := r.db.WithContext(ctx).Raw(`SELECT id, cluster_id, priority, polyclinic_id, doctor_id FROM queue_tickets
		WHERE registration_id = ? AND stage = ? AND status IN ('MENUNGGU','DIPANGGIL','DILAYANI','DILEWATI') ORDER BY id DESC LIMIT 1 FOR UPDATE`,
		registrationID, stage).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func (r *repository) FinishTicket(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Exec(`UPDATE queue_tickets SET status = 'SELESAI', finished_at = now(), served_at = coalesce(served_at, now()) WHERE id = ?`, id).Error
}

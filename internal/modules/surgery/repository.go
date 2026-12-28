package surgery

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul surgery.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	Rooms(ctx context.Context, activeOnly bool) ([]Room, error)
	LockRoom(ctx context.Context, id int64) (*Room, error)
	Candidates(ctx context.Context, search string) ([]CandidateRow, error)
	Staff(ctx context.Context, search, role string) ([]StaffRow, error)
	DoctorInfo(ctx context.Context, doctorID int64) (*doctorInfo, error)
	EmployeeExists(ctx context.Context, ids []int64) (int64, error)
	Icd9Exists(ctx context.Context, id int64) (bool, error)

	Schedules(ctx context.Context, q ScheduleQuery) ([]ScheduleRow, error)
	ScheduleRow(ctx context.Context, id int64) (*ScheduleRow, error)
	GetSchedule(ctx context.Context, id int64, lock bool) (*Schedule, error)
	CreateSchedule(ctx context.Context, s *Schedule) error
	SaveSchedule(ctx context.Context, s *Schedule) error
	RoomConflicts(ctx context.Context, roomID int64, start, end time.Time, excludeID int64) ([]ScheduleRow, error)
	OperatorConflicts(ctx context.Context, doctorID int64, start, end time.Time, excludeID int64) ([]ScheduleRow, error)

	Team(ctx context.Context, scheduleID int64) ([]TeamRow, error)
	ReplaceTeam(ctx context.Context, scheduleID int64, team []TeamInput) error

	Checklists(ctx context.Context, scheduleID int64) ([]Checklist, map[int64]string, error)
	GetChecklist(ctx context.Context, scheduleID int64, phase string, lock bool) (*Checklist, error)
	SaveChecklist(ctx context.Context, c *Checklist) error

	GetReport(ctx context.Context, scheduleID int64, lock bool) (*Report, error)
	SaveReport(ctx context.Context, r *Report) error
	ReportRow(ctx context.Context, scheduleID int64) (*ReportRow, error)

	Implants(ctx context.Context, scheduleID int64, search string) ([]ImplantRow, error)
	GetImplant(ctx context.Context, id int64, lock bool) (*Implant, error)
	CreateImplant(ctx context.Context, i *Implant) error
	SaveImplant(ctx context.Context, i *Implant) error
	DeleteImplant(ctx context.Context, id int64) error
}

type doctorInfo struct {
	DoctorID           int64
	EmployeeID         int64
	FullName           string
	EmployeeType       string
	Profession         string
	IsSurgeon          bool
	IsAnesthesiologist bool
	EmployeeStatus     string
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func (r *repository) Rooms(ctx context.Context, activeOnly bool) ([]Room, error) {
	tx := r.db.WithContext(ctx).Where("room_type NOT IN ('VK','CATH_LAB','ENDOSKOPI')")
	if activeOnly {
		tx = tx.Where("is_active")
	}
	var rows []Room
	err := tx.Order("code").Find(&rows).Error
	return rows, err
}

func (r *repository) LockRoom(ctx context.Context, id int64) (*Room, error) {
	var room Room
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&room, id).Error; err != nil {
		return nil, err
	}
	return &room, nil
}

func (r *repository) Candidates(ctx context.Context, search string) ([]CandidateRow, error) {
	tx := r.db.WithContext(ctx).Table("registrations rg").
		Select(`rg.id AS registration_id, rg.registration_no, rg.visit_type, rg.status, p.id AS patient_id, p.medical_record_no,
			p.full_name AS patient_name, p.gender, p.birth_date,
			coalesce(w.name || ' / ' || b.bed_code, pc.name) AS location`).
		Joins("JOIN patients p ON p.id = rg.patient_id").
		Joins("LEFT JOIN polyclinics pc ON pc.id = rg.polyclinic_id").
		Joins("LEFT JOIN admissions ad ON ad.registration_id = rg.id AND ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG')").
		Joins("LEFT JOIN bed_assignments ba ON ba.admission_id = ad.id AND ba.end_at IS NULL").
		Joins("LEFT JOIN beds b ON b.id = ba.bed_id").
		Joins("LEFT JOIN wards w ON w.id = b.ward_id").
		Where("rg.deleted_at IS NULL AND rg.status NOT IN ('BATAL','SELESAI','PULANG')").
		Where("rg.registration_at >= now() - interval '90 days'")
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(rg.registration_no) LIKE ?", like, like, like)
	}
	var rows []CandidateRow
	err := tx.Order("rg.registration_at DESC").Limit(30).Scan(&rows).Error
	return rows, err
}

func (r *repository) Staff(ctx context.Context, search, role string) ([]StaffRow, error) {
	tx := r.db.WithContext(ctx).Table("employees e").
		Select(`e.id AS employee_id, d.id AS doctor_id, trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)) AS full_name,
			e.profession, e.specialization`).
		Joins("LEFT JOIN doctors d ON d.employee_id = e.id AND d.deleted_at IS NULL").
		Where("e.deleted_at IS NULL AND e.status = 'AKTIF'")
	switch role {
	case "SURGEON":
		tx = tx.Where("d.id IS NOT NULL AND e.employee_type NOT IN ('PPDS','KOAS')")
	case "ANESTHESIOLOGIST":
		tx = tx.Where("d.is_anesthesiologist")
	case "CLINICAL":
		tx = tx.Where("e.profession IN ('DOKTER_UMUM','DOKTER_SPESIALIS','DOKTER_SUBSPESIALIS','DOKTER_GIGI','DOKTER_GIGI_SPESIALIS','PERAWAT','BIDAN')")
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(e.full_name) LIKE ? OR lower(coalesce(e.specialization,'')) LIKE ? OR e.employee_no LIKE ?", like, like, like)
	}
	var rows []StaffRow
	err := tx.Order("e.full_name").Limit(30).Scan(&rows).Error
	return rows, err
}

func (r *repository) DoctorInfo(ctx context.Context, doctorID int64) (*doctorInfo, error) {
	var rows []doctorInfo
	err := r.db.WithContext(ctx).Raw(`
		SELECT d.id AS doctor_id, e.id AS employee_id, trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)) AS full_name,
		       e.employee_type, e.profession, d.is_surgeon, d.is_anesthesiologist, e.status AS employee_status
		FROM doctors d JOIN employees e ON e.id = d.employee_id AND e.deleted_at IS NULL
		WHERE d.id = ? AND d.deleted_at IS NULL`, doctorID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) EmployeeExists(ctx context.Context, ids []int64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("employees").Where("id IN ? AND deleted_at IS NULL AND status = 'AKTIF'", ids).Count(&n).Error
	return n, err
}

func (r *repository) Icd9Exists(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Table("icd9cm_codes").Where("id = ?", id).Count(&n).Error
	return n > 0, err
}

func (r *repository) scheduleBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("or_schedules s").
		Select(`s.id, s.schedule_no, s.registration_id, rg.registration_no, rg.visit_type, s.patient_id, p.medical_record_no,
			p.full_name AS patient_name, p.gender, p.birth_date, p.allergy_summary, s.operating_room_id, o.code AS room_code, o.name AS room_name,
			s.icd9cm_id, ic.code AS icd9cm_code, s.procedure_name, s.surgery_class, s.urgency, s.planned_start, s.planned_end,
			s.actual_start, s.actual_end, s.operator_id,
			NULLIF(trim(concat_ws(' ', eo.front_title, eo.full_name, eo.back_title)), '') AS operator_name,
			s.anesthesiologist_id, NULLIF(trim(concat_ws(' ', ea.front_title, ea.full_name, ea.back_title)), '') AS anesthesiologist_nm,
			s.pre_diagnosis, s.status, s.postpone_reason,
			(SELECT count(*) FROM surgical_safety_checklists c WHERE c.or_schedule_id = s.id AND c.is_complete) AS checklist_done,
			(SELECT r.status FROM operation_reports r WHERE r.or_schedule_id = s.id AND r.deleted_at IS NULL) AS report_status,
			(SELECT count(*) FROM implant_records i WHERE i.or_schedule_id = s.id AND i.deleted_at IS NULL) AS implant_count`).
		Joins("JOIN registrations rg ON rg.id = s.registration_id").
		Joins("JOIN patients p ON p.id = s.patient_id").
		Joins("JOIN operating_rooms o ON o.id = s.operating_room_id").
		Joins("LEFT JOIN icd9cm_codes ic ON ic.id = s.icd9cm_id").
		Joins("LEFT JOIN doctors do2 ON do2.id = s.operator_id").
		Joins("LEFT JOIN employees eo ON eo.id = do2.employee_id").
		Joins("LEFT JOIN doctors da ON da.id = s.anesthesiologist_id").
		Joins("LEFT JOIN employees ea ON ea.id = da.employee_id").
		Where("s.deleted_at IS NULL")
}

func (r *repository) Schedules(ctx context.Context, q ScheduleQuery) ([]ScheduleRow, error) {
	tx := r.scheduleBase(ctx).Where("s.planned_start < ? AND s.planned_end > ?", q.To, q.From)
	if q.RoomID > 0 {
		tx = tx.Where("s.operating_room_id = ?", q.RoomID)
	}
	if q.Status != "" {
		tx = tx.Where("s.status = ?", q.Status)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(s.schedule_no) LIKE ? OR lower(s.procedure_name) LIKE ?", like, like, like, like)
	}
	var rows []ScheduleRow
	err := tx.Order("s.planned_start, o.code").Limit(500).Scan(&rows).Error
	return rows, err
}

func (r *repository) ScheduleRow(ctx context.Context, id int64) (*ScheduleRow, error) {
	var rows []ScheduleRow
	if err := r.scheduleBase(ctx).Where("s.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetSchedule(ctx context.Context, id int64, lock bool) (*Schedule, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var s Schedule
	if err := tx.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) CreateSchedule(ctx context.Context, s *Schedule) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *repository) SaveSchedule(ctx context.Context, s *Schedule) error {
	return r.db.WithContext(ctx).Omit("created_at", "created_by").Save(s).Error
}

// activeStatuses: jadwal yang masih menempati kamar/operator.
const activeStatuses = "('TERJADWAL','PRA_OP','BERLANGSUNG','RECOVERY')"

func (r *repository) RoomConflicts(ctx context.Context, roomID int64, start, end time.Time, excludeID int64) ([]ScheduleRow, error) {
	var rows []ScheduleRow
	err := r.scheduleBase(ctx).
		Where("s.operating_room_id = ? AND s.id <> ? AND s.status IN "+activeStatuses+" AND s.planned_start < ? AND s.planned_end > ?",
			roomID, excludeID, end, start).
		Order("s.planned_start").Scan(&rows).Error
	return rows, err
}

func (r *repository) OperatorConflicts(ctx context.Context, doctorID int64, start, end time.Time, excludeID int64) ([]ScheduleRow, error) {
	var rows []ScheduleRow
	err := r.scheduleBase(ctx).
		Where("(s.operator_id = ? OR s.anesthesiologist_id = ?) AND s.id <> ? AND s.status IN "+activeStatuses+" AND s.planned_start < ? AND s.planned_end > ?",
			doctorID, doctorID, excludeID, end, start).
		Order("s.planned_start").Scan(&rows).Error
	return rows, err
}

func (r *repository) Team(ctx context.Context, scheduleID int64) ([]TeamRow, error) {
	var rows []TeamRow
	err := r.db.WithContext(ctx).Table("or_team_members t").
		Select("t.id, t.employee_id, trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)) AS full_name, e.profession, t.role_type").
		Joins("JOIN employees e ON e.id = t.employee_id").
		Where("t.or_schedule_id = ?", scheduleID).
		Order(`array_position(ARRAY['OPERATOR','ASISTEN_1','ASISTEN_2','ANESTESI','PENATA_ANESTESI','SCRUB_NURSE','SIRKULER','PERAWAT_RECOVERY','DPJP_ANAK','PERFUSIONIS']::varchar[], t.role_type), e.full_name`).
		Scan(&rows).Error
	return rows, err
}

func (r *repository) ReplaceTeam(ctx context.Context, scheduleID int64, team []TeamInput) error {
	db := r.db.WithContext(ctx)
	if err := db.Where("or_schedule_id = ?", scheduleID).Delete(&TeamMember{}).Error; err != nil {
		return err
	}
	if len(team) == 0 {
		return nil
	}
	rows := make([]TeamMember, 0, len(team))
	for _, t := range team {
		rows = append(rows, TeamMember{OrScheduleID: scheduleID, EmployeeID: t.EmployeeID, RoleType: t.RoleType})
	}
	return db.Create(&rows).Error
}

func (r *repository) Checklists(ctx context.Context, scheduleID int64) ([]Checklist, map[int64]string, error) {
	var rows []Checklist
	if err := r.db.WithContext(ctx).Where("or_schedule_id = ?", scheduleID).Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	names := map[int64]string{}
	var ids []int64
	for _, c := range rows {
		if c.CompletedBy != nil {
			ids = append(ids, *c.CompletedBy)
		}
	}
	if len(ids) > 0 {
		var emps []struct {
			ID       int64
			FullName string
		}
		if err := r.db.WithContext(ctx).Table("employees").Select("id, full_name").Where("id IN ?", ids).Scan(&emps).Error; err != nil {
			return nil, nil, err
		}
		for _, e := range emps {
			names[e.ID] = e.FullName
		}
	}
	return rows, names, nil
}

func (r *repository) GetChecklist(ctx context.Context, scheduleID int64, phase string, lock bool) (*Checklist, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var c Checklist
	if err := tx.Where("or_schedule_id = ? AND phase = ?", scheduleID, phase).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) SaveChecklist(ctx context.Context, c *Checklist) error {
	if c.ID == 0 {
		return r.db.WithContext(ctx).Create(c).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(c).Error
}

func (r *repository) GetReport(ctx context.Context, scheduleID int64, lock bool) (*Report, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var rep Report
	if err := tx.Where("or_schedule_id = ?", scheduleID).First(&rep).Error; err != nil {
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

func (r *repository) ReportRow(ctx context.Context, scheduleID int64) (*ReportRow, error) {
	var rows []ReportRow
	err := r.db.WithContext(ctx).Table("operation_reports r").
		Select(`r.id, r.post_diagnosis, r.procedure_performed, r.findings, r.technique, r.blood_loss_ml, r.duration_minutes, r.specimen_sent,
			r.specimen_description, r.complications, r.post_op_orders, r.status,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS signed_by_name, r.signed_at, r.signature_hash, r.updated_at`).
		Joins("LEFT JOIN doctors d ON d.id = r.signed_by").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Where("r.or_schedule_id = ? AND r.deleted_at IS NULL", scheduleID).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func (r *repository) Implants(ctx context.Context, scheduleID int64, search string) ([]ImplantRow, error) {
	tx := r.db.WithContext(ctx).Table("implant_records i").
		Select(`i.id, i.or_schedule_id, s.schedule_no, s.procedure_name, i.patient_id, p.medical_record_no, p.full_name AS patient_name,
			i.implant_name, i.manufacturer, i.brand, i.model_no, i.serial_number, i.lot_number, i.size_spec, i.expiry_date, i.body_site,
			i.unit_price, i.is_consignment, i.implanted_at, i.explanted_at`).
		Joins("JOIN or_schedules s ON s.id = i.or_schedule_id").
		Joins("JOIN patients p ON p.id = i.patient_id").
		Where("i.deleted_at IS NULL")
	if scheduleID > 0 {
		tx = tx.Where("i.or_schedule_id = ?", scheduleID)
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where(`lower(i.serial_number) LIKE ? OR lower(coalesce(i.lot_number,'')) LIKE ? OR lower(i.implant_name) LIKE ?
			OR lower(coalesce(i.manufacturer,'')) LIKE ? OR p.medical_record_no LIKE ? OR lower(p.full_name) LIKE ?`, like, like, like, like, like, like)
	}
	var rows []ImplantRow
	err := tx.Order("i.implanted_at DESC").Limit(300).Scan(&rows).Error
	return rows, err
}

func (r *repository) GetImplant(ctx context.Context, id int64, lock bool) (*Implant, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var i Implant
	if err := tx.First(&i, id).Error; err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *repository) CreateImplant(ctx context.Context, i *Implant) error {
	return r.db.WithContext(ctx).Create(i).Error
}

func (r *repository) SaveImplant(ctx context.Context, i *Implant) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(i).Error
}

func (r *repository) DeleteImplant(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Implant{}, id).Error
}

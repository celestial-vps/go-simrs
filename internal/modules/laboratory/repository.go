package laboratory

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

type refRange struct {
	ParameterID int64
	Gender      *string
	AgeMinDays  int
	AgeMaxDays  int
	LowValue    *decimal.Decimal
	HighValue   *decimal.Decimal
	TextRange   *string
}

type itemInfo struct {
	ID         int64
	OrderID    int64
	TestID     int64
	TestCode   string
	TestName   string
	Discipline string
	Status     string
}

type previous struct {
	ParameterID int64
	ResultValue *string
	ResultAt    time.Time
}

// Repository adalah akses data modul laboratory.
type Repository interface {
	WithTx(tx *gorm.DB) Repository
	Tests(ctx context.Context, search, discipline string, ids []int64) ([]TestRow, error)
	ActivePatients(ctx context.Context, search string) ([]PatientLookupRow, error)
	Parameters(ctx context.Context, testIDs []int64) ([]ParameterRow, error)
	RefRanges(ctx context.Context, paramIDs []int64) ([]refRange, error)

	CreateOrder(ctx context.Context, o *Order, testIDs []int64) error
	Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error)
	OrderRow(ctx context.Context, id int64) (*OrderRow, int, error)
	GetOrder(ctx context.Context, id int64, lock bool) (*Order, error)
	SaveOrder(ctx context.Context, o *Order) error
	Items(ctx context.Context, orderID int64) ([]itemInfo, error)
	GetItem(ctx context.Context, id int64, lock bool) (*itemInfo, error)
	SetItemStatus(ctx context.Context, ids []int64, status string) error

	Results(ctx context.Context, itemIDs []int64) ([]Result, error)
	GetResult(ctx context.Context, itemID, paramID int64, lock bool) (*Result, error)
	GetResultByID(ctx context.Context, id int64, lock bool) (*Result, error)
	SaveResult(ctx context.Context, r *Result) error
	Previous(ctx context.Context, patientID int64, paramIDs []int64, beforeOrderID int64) ([]previous, error)
	UpdatePatientBlood(ctx context.Context, patientID int64, abo, rh *string) error

	Specimens(ctx context.Context, orderID int64) ([]SpecimenRow, error)
	SpecimenList(ctx context.Context, orderID int64) ([]Specimen, error)
	CreateSpecimen(ctx context.Context, s *Specimen) error
	SpecimenByBarcode(ctx context.Context, barcode string) (*Specimen, error)
	GetSpecimen(ctx context.Context, id int64) (*Specimen, error)
	SaveSpecimen(ctx context.Context, s *Specimen) error

	Cultures(ctx context.Context, itemIDs []int64) ([]Culture, error)
	Sensitivities(ctx context.Context, cultureIDs []int64) ([]Sensitivity, error)
	SaveCulture(ctx context.Context, c *Culture, sens []Sensitivity) error
	Pathologies(ctx context.Context, itemIDs []int64) ([]pathologyScan, error)
	GetPathology(ctx context.Context, itemID int64, lock bool) (*Pathology, error)
	SavePathology(ctx context.Context, p *Pathology) error

	ExpireBags(ctx context.Context) error
	Bags(ctx context.Context, q BagQuery) ([]BloodBag, error)
	GetBag(ctx context.Context, id int64, lock bool) (*BloodBag, error)
	CreateBag(ctx context.Context, b *BloodBag) error
	SaveBag(ctx context.Context, b *BloodBag) error
	Stock(ctx context.Context) ([]StockRow, error)
	CompatibleBags(ctx context.Context, component string, abos, rhs []string) ([]BloodBag, error)

	BloodRequests(ctx context.Context, status, search string) ([]BloodRequestRow, error)
	BloodRequestRow(ctx context.Context, id int64) (*BloodRequestRow, error)
	GetBloodRequest(ctx context.Context, id int64, lock bool) (*BloodRequest, error)
	CreateBloodRequest(ctx context.Context, r *BloodRequest) error
	SaveBloodRequest(ctx context.Context, r *BloodRequest) error
	Crossmatches(ctx context.Context, requestID int64) ([]CrossmatchRow, error)
	GetCrossmatch(ctx context.Context, requestID, bagID int64) (*Crossmatch, error)
	SaveCrossmatch(ctx context.Context, c *Crossmatch) error
	Transfusions(ctx context.Context, requestID int64) ([]TransfusionRow, error)
	CreateTransfusion(ctx context.Context, t *Transfusion) error
	AddFluidIntake(ctx context.Context, regID, patientID int64, at time.Time, volume int, desc string, by int64) error
	PatientBlood(ctx context.Context, patientID int64) (*string, *string, error)
}

type pathologyScan struct {
	Pathology
	PathologistName *string `gorm:"column:pathologist_name"`
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func (r *repository) lock(ctx context.Context, lock bool) *gorm.DB {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	return tx
}

// locationSQL: lokasi pasien saat ini (bangsal/bed bila dirawat, poli, atau jenis kunjungan).
const locationSQL = `coalesce((SELECT w.name || ' / ' || b.bed_code FROM admissions ad
		JOIN bed_assignments ba ON ba.admission_id = ad.id AND ba.end_at IS NULL
		JOIN beds b ON b.id = ba.bed_id JOIN wards w ON w.id = b.ward_id
		WHERE ad.registration_id = rg.id AND ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG') LIMIT 1),
	(SELECT pc.name FROM polyclinics pc WHERE pc.id = rg.polyclinic_id), rg.visit_type)`

// ------------------------------------------------------------ master

// ActivePatients: kunjungan yang masih berjalan (rawat inap aktif tanpa batas tanggal; RJ/IGD 7 hari terakhir).
func (r *repository) ActivePatients(ctx context.Context, search string) ([]PatientLookupRow, error) {
	like := response.LikePattern(search)
	var rows []PatientLookupRow
	err := r.db.WithContext(ctx).Table("registrations rg").
		Select(`rg.id AS registration_id, rg.registration_no, rg.visit_type, rg.status, p.id AS patient_id, p.medical_record_no,
			p.full_name AS patient_name, p.gender, p.birth_date, p.blood_type, p.rhesus, `+locationSQL+` AS location`).
		Joins("JOIN patients p ON p.id = rg.patient_id").
		Where("rg.deleted_at IS NULL AND rg.status NOT IN ('BATAL','SELESAI','PULANG')").
		Where(`rg.registration_at >= now() - interval '7 days' OR EXISTS (SELECT 1 FROM admissions ad WHERE ad.registration_id = rg.id
			AND ad.deleted_at IS NULL AND ad.status IN ('DIRAWAT','PERSIAPAN_PULANG'))`).
		Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(rg.registration_no) LIKE ?", like, like, like).
		Order("rg.registration_at DESC").Limit(30).Scan(&rows).Error
	return rows, err
}

func (r *repository) Tests(ctx context.Context, search, discipline string, ids []int64) ([]TestRow, error) {
	tx := r.db.WithContext(ctx).Table("lab_tests").
		Select("id, code, name, discipline, category, specimen_type, container_type, tat_minutes").
		Where("deleted_at IS NULL AND is_active")
	if len(ids) > 0 {
		tx = tx.Where("id IN ?", ids)
	}
	if discipline != "" {
		tx = tx.Where("discipline = ?", discipline)
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(name) LIKE ? OR lower(code) LIKE ? OR lower(coalesce(category,'')) LIKE ?", like, like, like)
	}
	var rows []TestRow
	err := tx.Order("discipline, category, name").Limit(300).Scan(&rows).Error
	return rows, err
}

func (r *repository) Parameters(ctx context.Context, testIDs []int64) ([]ParameterRow, error) {
	var rows []ParameterRow
	if len(testIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Table("lab_parameters").
		Select("id, test_id, code, name, unit, result_type, decimals, critical_low, critical_high, sort_order").
		Where("test_id IN ? AND deleted_at IS NULL", testIDs).Order("test_id, sort_order, id").Scan(&rows).Error
	return rows, err
}

func (r *repository) RefRanges(ctx context.Context, paramIDs []int64) ([]refRange, error) {
	var rows []refRange
	if len(paramIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Table("lab_reference_ranges").
		Select("parameter_id, gender, age_min_days, age_max_days, low_value, high_value, text_range").
		Where("parameter_id IN ?", paramIDs).Order("parameter_id, gender NULLS LAST").Scan(&rows).Error
	return rows, err
}

// ------------------------------------------------------------ order

func (r *repository) CreateOrder(ctx context.Context, o *Order, testIDs []int64) error {
	db := r.db.WithContext(ctx)
	if err := db.Create(o).Error; err != nil {
		return err
	}
	items := make([]OrderItem, 0, len(testIDs))
	for _, t := range testIDs {
		items = append(items, OrderItem{OrderID: o.ID, TestID: t, Status: "DIORDER"})
	}
	return db.Create(&items).Error
}

func (r *repository) orderBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("lab_orders o").
		Select(`o.id, o.order_no, o.registration_id, rg.registration_no, rg.visit_type, o.patient_id, p.medical_record_no, p.full_name AS patient_name,
			p.gender, p.birth_date, ` + locationSQL + ` AS location, e.full_name AS ordered_by_name, o.priority, o.clinical_info, o.fasting,
			o.status, o.ordered_at, (o.ordered_at::date - p.birth_date) AS age_days,
			(SELECT string_agg(t.name, ', ' ORDER BY t.name) FROM lab_order_items i JOIN lab_tests t ON t.id = i.test_id
			 WHERE i.order_id = o.id AND i.status <> 'BATAL') AS test_names,
			(SELECT count(*) FROM lab_results lr JOIN lab_order_items i ON i.id = lr.order_item_id WHERE i.order_id = o.id AND lr.is_critical) AS critical_count,
			(SELECT max(t.tat_minutes) FROM lab_order_items i JOIN lab_tests t ON t.id = i.test_id WHERE i.order_id = o.id) AS tat_minutes`).
		Joins("JOIN registrations rg ON rg.id = o.registration_id").
		Joins("JOIN patients p ON p.id = o.patient_id").
		Joins("LEFT JOIN employees e ON e.id = o.ordered_by").
		Where("o.deleted_at IS NULL")
}

func (r *repository) Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error) {
	tx := r.orderBase(ctx)
	if q.RegistrationID > 0 {
		tx = tx.Where("o.registration_id = ?", q.RegistrationID)
	}
	if q.Status != "" {
		tx = tx.Where("o.status = ?", q.Status)
	} else if q.Active {
		tx = tx.Where("o.status NOT IN ('DIVALIDASI','BATAL')")
	}
	if q.Date != nil {
		tx = tx.Where("o.ordered_at >= ? AND o.ordered_at < ?", *q.Date, q.Date.AddDate(0, 0, 1))
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(o.order_no) LIKE ?", like, like, like)
	}
	var rows []OrderRow
	err := tx.Order("CASE o.priority WHEN 'CITO' THEN 0 WHEN 'URGENT' THEN 1 ELSE 2 END, o.ordered_at DESC").Limit(300).Scan(&rows).Error
	return rows, err
}

func (r *repository) OrderRow(ctx context.Context, id int64) (*OrderRow, int, error) {
	var rows []struct {
		OrderRow
		AgeDays int `gorm:"column:age_days"`
	}
	err := r.orderBase(ctx).Where("o.id = ?", id).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return nil, 0, gorm.ErrRecordNotFound
	}
	return &rows[0].OrderRow, rows[0].AgeDays, nil
}

func (r *repository) GetOrder(ctx context.Context, id int64, lock bool) (*Order, error) {
	var o Order
	if err := r.lock(ctx, lock).First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *repository) SaveOrder(ctx context.Context, o *Order) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(o).Error
}

func (r *repository) itemBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("lab_order_items i").
		Select("i.id, i.order_id, i.test_id, t.code AS test_code, t.name AS test_name, t.discipline, i.status").
		Joins("JOIN lab_tests t ON t.id = i.test_id")
}

func (r *repository) Items(ctx context.Context, orderID int64) ([]itemInfo, error) {
	var rows []itemInfo
	err := r.itemBase(ctx).Where("i.order_id = ?", orderID).Order("t.discipline, t.name").Scan(&rows).Error
	return rows, err
}

func (r *repository) GetItem(ctx context.Context, id int64, lock bool) (*itemInfo, error) {
	tx := r.itemBase(ctx).Where("i.id = ?", id)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: "i"}})
	}
	var rows []itemInfo
	if err := tx.Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) SetItemStatus(ctx context.Context, ids []int64, status string) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&OrderItem{}).Where("id IN ?", ids).Updates(map[string]any{"status": status, "updated_at": time.Now()}).Error
}

// ------------------------------------------------------------ hasil

func (r *repository) Results(ctx context.Context, itemIDs []int64) ([]Result, error) {
	var rows []Result
	if len(itemIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Where("order_item_id IN ?", itemIDs).Find(&rows).Error
	return rows, err
}

func (r *repository) GetResult(ctx context.Context, itemID, paramID int64, lock bool) (*Result, error) {
	var res Result
	if err := r.lock(ctx, lock).Where("order_item_id = ? AND parameter_id = ?", itemID, paramID).First(&res).Error; err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *repository) GetResultByID(ctx context.Context, id int64, lock bool) (*Result, error) {
	var res Result
	if err := r.lock(ctx, lock).First(&res, id).Error; err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *repository) SaveResult(ctx context.Context, res *Result) error {
	if res.ID == 0 {
		return r.db.WithContext(ctx).Create(res).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(res).Error
}

// Previous: hasil tervalidasi terakhir pasien untuk parameter yang sama dari order sebelumnya (delta check).
func (r *repository) Previous(ctx context.Context, patientID int64, paramIDs []int64, beforeOrderID int64) ([]previous, error) {
	var rows []previous
	if len(paramIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (lr.parameter_id) lr.parameter_id, lr.result_value, lr.result_at
		FROM lab_results lr
		JOIN lab_order_items i ON i.id = lr.order_item_id
		JOIN lab_orders o ON o.id = i.order_id AND o.deleted_at IS NULL
		WHERE o.patient_id = ? AND o.id < ? AND lr.parameter_id IN ? AND lr.status IN ('FINAL','DIKOREKSI') AND lr.validated_at IS NOT NULL
		ORDER BY lr.parameter_id, lr.result_at DESC`, patientID, beforeOrderID, paramIDs).Scan(&rows).Error
	return rows, err
}

func (r *repository) UpdatePatientBlood(ctx context.Context, patientID int64, abo, rh *string) error {
	fields := map[string]any{}
	if abo != nil {
		fields["blood_type"] = *abo
	}
	if rh != nil {
		fields["rhesus"] = *rh
	}
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Table("patients").Where("id = ?", patientID).Updates(fields).Error
}

// ------------------------------------------------------------ spesimen

func (r *repository) Specimens(ctx context.Context, orderID int64) ([]SpecimenRow, error) {
	var rows []SpecimenRow
	err := r.db.WithContext(ctx).Table("lab_specimens s").
		Select(`s.id, s.specimen_barcode, s.specimen_type, s.container_type, s.collected_at, ec.full_name AS collected_by_name,
			s.received_at, er.full_name AS received_by_name, s.rejection_reason, s.status`).
		Joins("LEFT JOIN employees ec ON ec.id = s.collected_by").
		Joins("LEFT JOIN employees er ON er.id = s.received_by").
		Where("s.order_id = ?", orderID).Order("s.id").Scan(&rows).Error
	return rows, err
}

func (r *repository) SpecimenList(ctx context.Context, orderID int64) ([]Specimen, error) {
	var rows []Specimen
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Order("id").Find(&rows).Error
	return rows, err
}

func (r *repository) CreateSpecimen(ctx context.Context, s *Specimen) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *repository) SpecimenByBarcode(ctx context.Context, barcode string) (*Specimen, error) {
	var s Specimen
	if err := r.lock(ctx, true).Where("specimen_barcode = ?", barcode).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) GetSpecimen(ctx context.Context, id int64) (*Specimen, error) {
	var s Specimen
	if err := r.lock(ctx, true).First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) SaveSpecimen(ctx context.Context, s *Specimen) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(s).Error
}

// ------------------------------------------------------------ mikro & PA

func (r *repository) Cultures(ctx context.Context, itemIDs []int64) ([]Culture, error) {
	var rows []Culture
	if len(itemIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Where("order_item_id IN ?", itemIDs).Order("id").Find(&rows).Error
	return rows, err
}

func (r *repository) Sensitivities(ctx context.Context, cultureIDs []int64) ([]Sensitivity, error) {
	var rows []Sensitivity
	if len(cultureIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Where("culture_id IN ?", cultureIDs).Order("antibiotic").Find(&rows).Error
	return rows, err
}

func (r *repository) SaveCulture(ctx context.Context, c *Culture, sens []Sensitivity) error {
	db := r.db.WithContext(ctx)
	if c.ID == 0 {
		if err := db.Create(c).Error; err != nil {
			return err
		}
	} else if err := db.Omit("created_at").Save(c).Error; err != nil {
		return err
	}
	if err := db.Where("culture_id = ?", c.ID).Delete(&Sensitivity{}).Error; err != nil {
		return err
	}
	if len(sens) == 0 {
		return nil
	}
	for i := range sens {
		sens[i].CultureID = c.ID
	}
	return db.Create(&sens).Error
}

func (r *repository) Pathologies(ctx context.Context, itemIDs []int64) ([]pathologyScan, error) {
	var rows []pathologyScan
	if len(itemIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).Table("pathology_reports pr").
		Select("pr.*, NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS pathologist_name").
		Joins("LEFT JOIN doctors d ON d.id = pr.pathologist_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Where("pr.order_item_id IN ?", itemIDs).Order("pr.id").Scan(&rows).Error
	return rows, err
}

func (r *repository) GetPathology(ctx context.Context, itemID int64, lock bool) (*Pathology, error) {
	var p Pathology
	if err := r.lock(ctx, lock).Where("order_item_id = ?", itemID).Order("id DESC").First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) SavePathology(ctx context.Context, p *Pathology) error {
	if p.ID == 0 {
		return r.db.WithContext(ctx).Create(p).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(p).Error
}

// ------------------------------------------------------------ bank darah

// ExpireBags menandai kantong kedaluwarsa (tersedia/dicadangkan/crossmatch) secara otomatis.
func (r *repository) ExpireBags(ctx context.Context) error {
	return r.db.WithContext(ctx).Exec(`UPDATE blood_bags SET status = 'KEDALUWARSA', updated_at = now()
		WHERE deleted_at IS NULL AND status IN ('TERSEDIA','DICADANGKAN','CROSSMATCH') AND expiry_date < CURRENT_DATE`).Error
}

func (r *repository) Bags(ctx context.Context, q BagQuery) ([]BloodBag, error) {
	tx := r.db.WithContext(ctx).Model(&BloodBag{})
	if q.Status != "" {
		tx = tx.Where("status = ?", q.Status)
	}
	if q.AboGroup != "" {
		tx = tx.Where("abo_group = ?", q.AboGroup)
	}
	if q.Rhesus != "" {
		tx = tx.Where("rhesus = ?", q.Rhesus)
	}
	if q.Component != "" {
		tx = tx.Where("component = ?", q.Component)
	}
	if q.Search != "" {
		tx = tx.Where("lower(bag_no) LIKE ?", response.LikePattern(q.Search))
	}
	var rows []BloodBag
	err := tx.Order("expiry_date, bag_no").Limit(500).Find(&rows).Error
	return rows, err
}

func (r *repository) GetBag(ctx context.Context, id int64, lock bool) (*BloodBag, error) {
	var b BloodBag
	if err := r.lock(ctx, lock).First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repository) CreateBag(ctx context.Context, b *BloodBag) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *repository) SaveBag(ctx context.Context, b *BloodBag) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(b).Error
}

func (r *repository) Stock(ctx context.Context) ([]StockRow, error) {
	var rows []StockRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT abo_group, rhesus, component,
		       count(*) FILTER (WHERE status = 'TERSEDIA') AS available,
		       count(*) FILTER (WHERE status IN ('DICADANGKAN','CROSSMATCH')) AS reserved,
		       count(*) FILTER (WHERE status = 'TERSEDIA' AND expiry_date <= CURRENT_DATE + 3) AS expiring
		FROM blood_bags WHERE deleted_at IS NULL AND status IN ('TERSEDIA','DICADANGKAN','CROSSMATCH')
		GROUP BY abo_group, rhesus, component ORDER BY component, abo_group, rhesus`).Scan(&rows).Error
	return rows, err
}

// CompatibleBags: kantong tersedia sesuai komponen & golongan kompatibel, FEFO (kedaluwarsa terdekat dulu).
func (r *repository) CompatibleBags(ctx context.Context, component string, abos, rhs []string) ([]BloodBag, error) {
	var rows []BloodBag
	err := r.db.WithContext(ctx).
		Where("status = 'TERSEDIA' AND component = ? AND abo_group IN ? AND rhesus IN ? AND expiry_date >= CURRENT_DATE", component, abos, rhs).
		Order("expiry_date, id").Limit(50).Find(&rows).Error
	return rows, err
}

func (r *repository) brBase(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("blood_requests br").
		Select(`br.id, br.request_no, br.registration_id, rg.registration_no, br.patient_id, p.medical_record_no, p.full_name AS patient_name,
			` + locationSQL + ` AS location, e.full_name AS requested_by_name, br.patient_abo, br.patient_rhesus, br.component, br.qty_bags,
			br.urgency, br.indication, br.hb_value, br.status, br.requested_at,
			(SELECT count(*) FROM crossmatch_tests c JOIN blood_bags b ON b.id = c.blood_bag_id
			 WHERE c.request_id = br.id AND c.major_result = 'COMPATIBLE' AND c.minor_result = 'COMPATIBLE'
			   AND b.status IN ('DICADANGKAN','DIKELUARKAN','DITRANSFUSIKAN')) AS compatible_count,
			(SELECT count(*) FROM crossmatch_tests c JOIN blood_bags b ON b.id = c.blood_bag_id
			 WHERE c.request_id = br.id AND b.status IN ('DIKELUARKAN','DITRANSFUSIKAN')) AS issued_count`).
		Joins("JOIN registrations rg ON rg.id = br.registration_id").
		Joins("JOIN patients p ON p.id = br.patient_id").
		Joins("LEFT JOIN employees e ON e.id = br.requested_by").
		Where("br.deleted_at IS NULL")
}

func (r *repository) BloodRequests(ctx context.Context, status, search string) ([]BloodRequestRow, error) {
	tx := r.brBase(ctx)
	if status != "" {
		tx = tx.Where("br.status = ?", status)
	} else {
		tx = tx.Where("br.status NOT IN ('SELESAI','BATAL') OR br.requested_at >= now() - interval '3 days'")
	}
	if search != "" {
		like := response.LikePattern(search)
		tx = tx.Where("lower(p.full_name) LIKE ? OR p.medical_record_no LIKE ? OR lower(br.request_no) LIKE ?", like, like, like)
	}
	var rows []BloodRequestRow
	err := tx.Order("CASE br.urgency WHEN 'MTP' THEN 0 WHEN 'CITO' THEN 1 WHEN 'URGENT' THEN 2 ELSE 3 END, br.requested_at DESC").Limit(200).Scan(&rows).Error
	return rows, err
}

func (r *repository) BloodRequestRow(ctx context.Context, id int64) (*BloodRequestRow, error) {
	var rows []BloodRequestRow
	if err := r.brBase(ctx).Where("br.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func (r *repository) GetBloodRequest(ctx context.Context, id int64, lock bool) (*BloodRequest, error) {
	var b BloodRequest
	if err := r.lock(ctx, lock).First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repository) CreateBloodRequest(ctx context.Context, b *BloodRequest) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *repository) SaveBloodRequest(ctx context.Context, b *BloodRequest) error {
	return r.db.WithContext(ctx).Omit("created_at").Save(b).Error
}

func (r *repository) Crossmatches(ctx context.Context, requestID int64) ([]CrossmatchRow, error) {
	var rows []CrossmatchRow
	err := r.db.WithContext(ctx).Table("crossmatch_tests c").
		Select(`c.id, c.blood_bag_id, b.bag_no, b.abo_group, b.rhesus, b.component, b.volume_ml, b.expiry_date, b.status AS bag_status,
			c.major_result, c.minor_result, c.auto_control, e.full_name AS tested_by_name, c.tested_at, c.valid_until,
			(c.major_result = 'COMPATIBLE' AND c.minor_result = 'COMPATIBLE') AS is_compatible`).
		Joins("JOIN blood_bags b ON b.id = c.blood_bag_id").
		Joins("LEFT JOIN employees e ON e.id = c.tested_by").
		Where("c.request_id = ?", requestID).Order("c.tested_at").Scan(&rows).Error
	return rows, err
}

func (r *repository) GetCrossmatch(ctx context.Context, requestID, bagID int64) (*Crossmatch, error) {
	var c Crossmatch
	if err := r.lock(ctx, true).Where("request_id = ? AND blood_bag_id = ?", requestID, bagID).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) SaveCrossmatch(ctx context.Context, c *Crossmatch) error {
	if c.ID == 0 {
		return r.db.WithContext(ctx).Create(c).Error
	}
	return r.db.WithContext(ctx).Omit("created_at").Save(c).Error
}

func (r *repository) Transfusions(ctx context.Context, requestID int64) ([]TransfusionRow, error) {
	var rows []TransfusionRow
	err := r.db.WithContext(ctx).Table("blood_transfusions t").
		Select(`t.id, t.blood_bag_id, b.bag_no, t.started_at, t.ended_at, t.volume_given_ml, t.reaction,
			ea.full_name AS administered_by_name, ev.full_name AS verified_by_name`).
		Joins("JOIN blood_bags b ON b.id = t.blood_bag_id").
		Joins("LEFT JOIN employees ea ON ea.id = t.administered_by").
		Joins("LEFT JOIN employees ev ON ev.id = t.verified_by").
		Where("t.request_id = ?", requestID).Order("t.started_at").Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateTransfusion(ctx context.Context, t *Transfusion) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *repository) AddFluidIntake(ctx context.Context, regID, patientID int64, at time.Time, volume int, desc string, by int64) error {
	return r.db.WithContext(ctx).Exec(`INSERT INTO fluid_balance_entries (registration_id, patient_id, recorded_at, direction, fluid_type, description, volume_ml, recorded_by)
		VALUES (?,?,?,'INTAKE','TRANSFUSI',?,?,?)`, regID, patientID, at, desc, volume, by).Error
}

func (r *repository) PatientBlood(ctx context.Context, patientID int64) (*string, *string, error) {
	var rows []struct {
		BloodType *string
		Rhesus    *string
	}
	if err := r.db.WithContext(ctx).Raw("SELECT blood_type, rhesus FROM patients WHERE id = ?", patientID).Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, nil
	}
	return rows[0].BloodType, rows[0].Rhesus, nil
}

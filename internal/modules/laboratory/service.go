package laboratory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/dberr"
	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis laboratorium & bank darah.
type Service interface {
	Tests(ctx context.Context, search, discipline string) ([]TestRow, error)
	ActivePatients(ctx context.Context, search string) ([]PatientLookupRow, error)
	CreateOrder(ctx context.Context, req OrderRequest, userID int64) (*OrderDetail, error)
	Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error)
	Detail(ctx context.Context, id int64) (*OrderDetail, error)
	Cancel(ctx context.Context, id int64, reason string) (*OrderDetail, error)
	Collect(ctx context.Context, id int64, userID int64) (*OrderDetail, error)
	ReceiveSpecimen(ctx context.Context, barcode string, userID int64) (*OrderDetail, error)
	RejectSpecimen(ctx context.Context, specimenID int64, reason string) (*OrderDetail, error)
	SaveResults(ctx context.Context, id int64, req ResultsRequest, userID int64) (*OrderDetail, error)
	NotifyCritical(ctx context.Context, resultID int64) (*OrderDetail, error)
	Validate(ctx context.Context, id int64, userID int64) (*OrderDetail, error)
	SaveCulture(ctx context.Context, itemID int64, req CultureRequest, userID int64) (*OrderDetail, error)
	SavePathology(ctx context.Context, itemID int64, req PathologyRequest, userID int64) (*OrderDetail, error)
	SignPathology(ctx context.Context, itemID int64, userID int64) (*OrderDetail, error)

	Stock(ctx context.Context) ([]StockRow, error)
	Bags(ctx context.Context, q BagQuery) ([]BagRow, error)
	ReceiveBag(ctx context.Context, req BagRequest) (*BagRow, error)
	DiscardBag(ctx context.Context, id int64, req DiscardRequest) (*BagRow, error)
	BloodRequests(ctx context.Context, status, search string) ([]BloodRequestRow, error)
	BloodRequestDetail(ctx context.Context, id int64) (*BloodRequestDetail, error)
	CreateBloodRequest(ctx context.Context, req BloodRequestInput, userID int64) (*BloodRequestDetail, error)
	CompatibleBags(ctx context.Context, requestID int64) ([]BagRow, error)
	Crossmatch(ctx context.Context, requestID int64, req CrossmatchInput, userID int64) (*BloodRequestDetail, error)
	Issue(ctx context.Context, requestID int64, req IssueRequest) (*BloodRequestDetail, error)
	Transfuse(ctx context.Context, requestID int64, req TransfusionRequest, userID int64) (*BloodRequestDetail, error)
	CancelBloodRequest(ctx context.Context, requestID int64) (*BloodRequestDetail, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

// choiceOptions: pilihan hasil untuk parameter bertipe PILIHAN.
var choiceOptions = map[string][]string{
	"PROT":  {"Negatif", "Trace", "+1", "+2", "+3", "+4"},
	"GLU_U": {"Negatif", "Trace", "+1", "+2", "+3", "+4"},
	"NS1":   {"Negatif", "Positif"},
	"ABO":   {"A", "B", "AB", "O"},
	"RH":    {"+", "-"},
}

func optionsFor(p ParameterRow) []string {
	if p.ResultType != "PILIHAN" {
		return []string{}
	}
	if o, ok := choiceOptions[p.Code]; ok {
		return o
	}
	return []string{"Negatif", "Positif"}
}

func kindOf(discipline string) string {
	switch discipline {
	case "MIKROBIOLOGI":
		return "KULTUR"
	case "PATOLOGI_ANATOMI":
		return "PA"
	}
	return "PARAMETER"
}

func (s *service) Tests(ctx context.Context, search, discipline string) ([]TestRow, error) {
	rows, err := s.repo.Tests(ctx, strings.TrimSpace(search), discipline, nil)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, t := range rows {
		ids = append(ids, t.ID)
	}
	params, err := s.repo.Parameters(ctx, ids)
	if err != nil {
		return nil, err
	}
	byTest := map[int64][]ParameterRow{}
	for _, p := range params {
		p.Options = optionsFor(p)
		byTest[p.TestID] = append(byTest[p.TestID], p)
	}
	for i := range rows {
		rows[i].Parameters = byTest[rows[i].ID]
		if rows[i].Parameters == nil {
			rows[i].Parameters = []ParameterRow{}
		}
	}
	if rows == nil {
		rows = []TestRow{}
	}
	return rows, nil
}

// ActivePatients mencari kunjungan aktif (minimal 2 karakter) untuk permintaan darah / order lab dari unit penunjang.
func (s *service) ActivePatients(ctx context.Context, search string) ([]PatientLookupRow, error) {
	search = strings.TrimSpace(search)
	if len([]rune(search)) < 2 {
		return []PatientLookupRow{}, nil
	}
	rows, err := s.repo.ActivePatients(ctx, search)
	if rows == nil {
		rows = []PatientLookupRow{}
	}
	return rows, err
}

// ------------------------------------------------------------ flag otomatis

func pickRange(ranges []refRange, gender string, ageDays int) *refRange {
	var generic *refRange
	for i := range ranges {
		rg := &ranges[i]
		if ageDays < rg.AgeMinDays || ageDays > rg.AgeMaxDays {
			continue
		}
		if rg.Gender != nil && *rg.Gender == gender {
			return rg
		}
		if rg.Gender == nil && generic == nil {
			generic = rg
		}
	}
	return generic
}

func fmtNum(d decimal.Decimal, places int16) string {
	return strings.Replace(d.StringFixed(int32(places)), ".", ",", 1)
}

func referenceText(rg *refRange, places int16) *string {
	if rg == nil {
		return nil
	}
	if rg.TextRange != nil {
		return rg.TextRange
	}
	var t string
	switch {
	case rg.LowValue != nil && rg.HighValue != nil:
		t = fmtNum(*rg.LowValue, places) + " – " + fmtNum(*rg.HighValue, places)
	case rg.HighValue != nil:
		t = "< " + fmtNum(*rg.HighValue, places)
	case rg.LowValue != nil:
		t = "> " + fmtNum(*rg.LowValue, places)
	default:
		return nil
	}
	return &t
}

type evaluated struct {
	value    string
	numeric  *decimal.Decimal
	ref      *string
	flag     *string
	critical bool
}

func strp(s string) *string { return &s }

// evaluate memvalidasi nilai dan menentukan flag N/L/H/LL/HH/A/POS/NEG berdasarkan rujukan & nilai kritis.
func evaluate(p ParameterRow, ranges []refRange, gender string, ageDays int, raw string) (*evaluated, error) {
	raw = strings.TrimSpace(raw)
	rg := pickRange(ranges, gender, ageDays)
	ev := &evaluated{value: raw, ref: referenceText(rg, p.Decimals)}
	field := map[string]string{fmt.Sprintf("parameter_%d", p.ID): ""}
	switch p.ResultType {
	case "NUMERIK":
		norm := strings.ReplaceAll(raw, ",", ".")
		v, err := decimal.NewFromString(norm)
		if err != nil {
			field[fmt.Sprintf("parameter_%d", p.ID)] = "Harus angka"
			return nil, response.Unprocessable(p.Name+": hasil harus berupa angka", field)
		}
		v = v.Round(int32(p.Decimals))
		ev.numeric, ev.value = &v, fmtNum(v, p.Decimals)
		flag := ""
		if rg != nil {
			flag = "N"
			if rg.LowValue != nil && v.LessThan(*rg.LowValue) {
				flag = "L"
			}
			if rg.HighValue != nil && v.GreaterThan(*rg.HighValue) {
				flag = "H"
			}
		}
		if p.CriticalLow != nil && v.LessThanOrEqual(*p.CriticalLow) {
			flag, ev.critical = "LL", true
		}
		if p.CriticalHigh != nil && v.GreaterThanOrEqual(*p.CriticalHigh) {
			flag, ev.critical = "HH", true
		}
		if flag != "" {
			ev.flag = &flag
		}
	case "PILIHAN":
		opts := optionsFor(p)
		found := ""
		for _, o := range opts {
			if strings.EqualFold(o, raw) {
				found = o
			}
		}
		if found == "" {
			field[fmt.Sprintf("parameter_%d", p.ID)] = "Pilih: " + strings.Join(opts, ", ")
			return nil, response.Unprocessable(p.Name+": pilihan hasil tidak valid", field)
		}
		ev.value = found
		fallthrough
	default:
		if ev.ref != nil {
			lv := strings.ToLower(ev.value)
			switch {
			case strings.EqualFold(ev.value, *ev.ref):
				ev.flag = strp("N")
				if strings.HasPrefix(lv, "neg") {
					ev.flag = strp("NEG")
				}
			case strings.HasPrefix(lv, "pos") || strings.HasPrefix(lv, "+") || lv == "trace":
				ev.flag = strp("POS")
			default:
				ev.flag = strp("A")
			}
		}
	}
	return ev, nil
}

// ------------------------------------------------------------ order

func (s *service) CreateOrder(ctx context.Context, req OrderRequest, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	ids := []int64{}
	for _, id := range req.TestIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	tests, err := s.repo.Tests(ctx, "", "", ids)
	if err != nil {
		return nil, err
	}
	if len(tests) != len(ids) {
		return nil, response.Unprocessable("Ada pemeriksaan yang tidak ditemukan/tidak aktif", map[string]string{"test_ids": "Periksa daftar pemeriksaan"})
	}
	prio := req.Priority
	if prio == "" {
		prio = "ROUTINE"
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		reg, err := clinical.GetRegistration(ctx, tx, req.RegistrationID, true)
		if err != nil {
			return err
		}
		if reg.Status == "BATAL" || reg.Status == "SELESAI" || reg.Status == "PULANG" {
			return response.Conflict("Kunjungan sudah ditutup (" + reg.Status + ")")
		}
		no, err := docnumber.Daily(ctx, tx, "LAB_ORDER", "LAB", time.Now(), 5)
		if err != nil {
			return err
		}
		o := &Order{OrderNo: no, RegistrationID: reg.ID, PatientID: reg.PatientID, OrderedBy: &st.EmployeeID, Priority: prio,
			ClinicalInfo: clinical.Clean(req.ClinicalInfo), Fasting: req.Fasting, Status: "DIORDER", OrderedAt: time.Now()}
		if err := s.repo.WithTx(tx).CreateOrder(ctx, o, ids); err != nil {
			return err
		}
		id = o.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func (s *service) Orders(ctx context.Context, q OrderQuery) ([]OrderRow, error) {
	q.Search = strings.TrimSpace(q.Search)
	rows, err := s.repo.Orders(ctx, q)
	if rows == nil {
		rows = []OrderRow{}
	}
	return rows, err
}

func (s *service) Detail(ctx context.Context, id int64) (*OrderDetail, error) {
	row, age, err := s.repo.OrderRow(ctx, id)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	d := &OrderDetail{OrderRow: *row, AgeDays: age, Items: []ItemRow{}}
	items, err := s.repo.Items(ctx, id)
	if err != nil {
		return nil, err
	}
	var testIDs, itemIDs []int64
	for _, it := range items {
		testIDs = append(testIDs, it.TestID)
		itemIDs = append(itemIDs, it.ID)
	}
	params, err := s.repo.Parameters(ctx, testIDs)
	if err != nil {
		return nil, err
	}
	results, err := s.repo.Results(ctx, itemIDs)
	if err != nil {
		return nil, err
	}
	byKey := map[string]Result{}
	for _, r := range results {
		byKey[fmt.Sprintf("%d|%d", r.OrderItemID, r.ParameterID)] = r
	}
	paramIDs := make([]int64, 0, len(params))
	for _, p := range params {
		paramIDs = append(paramIDs, p.ID)
	}
	prevRows, err := s.repo.Previous(ctx, row.PatientID, paramIDs, id)
	if err != nil {
		return nil, err
	}
	prev := map[int64]previous{}
	for _, p := range prevRows {
		prev[p.ParameterID] = p
	}
	cultures, err := s.repo.Cultures(ctx, itemIDs)
	if err != nil {
		return nil, err
	}
	var cultureIDs []int64
	for _, c := range cultures {
		cultureIDs = append(cultureIDs, c.ID)
	}
	sens, err := s.repo.Sensitivities(ctx, cultureIDs)
	if err != nil {
		return nil, err
	}
	paths, err := s.repo.Pathologies(ctx, itemIDs)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		ir := ItemRow{ID: it.ID, TestID: it.TestID, TestCode: it.TestCode, TestName: it.TestName, Discipline: it.Discipline,
			Kind: kindOf(it.Discipline), Status: it.Status, Results: []ResultRow{}}
		for _, p := range params {
			if p.TestID != it.TestID {
				continue
			}
			rr := ResultRow{ParameterID: p.ID, ParameterCode: p.Code, ParameterName: p.Name, ResultType: p.ResultType, Decimals: p.Decimals,
				Options: optionsFor(p), Unit: p.Unit}
			if r, ok := byKey[fmt.Sprintf("%d|%d", it.ID, p.ID)]; ok {
				id := r.ID
				rr.ID, rr.ResultValue, rr.ResultNumeric, rr.ReferenceText, rr.Flag = &id, r.ResultValue, r.ResultNumeric, r.ReferenceText, r.Flag
				rr.IsCritical, rr.CriticalNotifiedAt, rr.Status, rr.ValidatedAt = r.IsCritical, r.CriticalNotifiedAt, &r.Status, r.ValidatedAt
				if r.Unit != nil {
					rr.Unit = r.Unit
				}
			}
			if pv, ok := prev[p.ID]; ok {
				at := pv.ResultAt
				rr.PreviousValue, rr.PreviousAt = pv.ResultValue, &at
			}
			ir.Results = append(ir.Results, rr)
		}
		for _, c := range cultures {
			if c.OrderItemID == it.ID {
				cr := &CultureRow{ID: c.ID, SpecimenSource: c.SpecimenSource, GramStain: c.GramStain, Organism: c.Organism, ColonyCount: c.ColonyCount,
					GrowthStatus: c.GrowthStatus, IsMdro: c.IsMdro, ReportedAt: c.ReportedAt, Sensitivities: []Sensitivity{}}
				for _, x := range sens {
					if x.CultureID == c.ID {
						cr.Sensitivities = append(cr.Sensitivities, x)
					}
				}
				ir.Culture = cr
			}
		}
		for _, p := range paths {
			if p.OrderItemID == it.ID {
				ir.Pathology = &PathologyRow{ID: p.ID, SpecimenSite: p.SpecimenSite, Macroscopic: p.Macroscopic, Microscopic: p.Microscopic,
					Conclusion: p.Conclusion, PathologistName: p.PathologistName, Status: p.Status, SignedAt: p.SignedAt}
			}
		}
		d.Items = append(d.Items, ir)
	}
	if d.Specimens, err = s.repo.Specimens(ctx, id); err != nil {
		return nil, err
	}
	if d.Specimens == nil {
		d.Specimens = []SpecimenRow{}
	}
	return d, nil
}

func (s *service) Cancel(ctx context.Context, id int64, reason string) (*OrderDetail, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, response.Unprocessable("Alasan wajib diisi", map[string]string{"reason": "Wajib diisi"})
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		o, err := repo.GetOrder(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if o.Status != "DIORDER" && o.Status != "SPESIMEN_DIAMBIL" {
			return response.Conflict("Order yang sudah diterima/diproses laboratorium tidak dapat dibatalkan (status: " + o.Status + ")")
		}
		items, err := repo.Items(ctx, id)
		if err != nil {
			return err
		}
		ids := make([]int64, 0, len(items))
		for _, it := range items {
			ids = append(ids, it.ID)
		}
		if err := repo.SetItemStatus(ctx, ids, "BATAL"); err != nil {
			return err
		}
		info := "[DIBATALKAN: " + reason + "]"
		if o.ClinicalInfo != nil {
			info = *o.ClinicalInfo + "\n" + info
		}
		o.Status, o.ClinicalInfo = "BATAL", &info
		return repo.SaveOrder(ctx, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

// Collect membuat label spesimen per jenis spesimen/wadah yang belum punya spesimen aktif.
func (s *service) Collect(ctx context.Context, id int64, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		o, err := repo.GetOrder(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if o.Status != "DIORDER" && o.Status != "SPESIMEN_DIAMBIL" {
			return response.Conflict("Spesimen hanya diambil untuk order DIORDER (status: " + o.Status + ")")
		}
		items, err := repo.Items(ctx, id)
		if err != nil {
			return err
		}
		var testIDs []int64
		for _, it := range items {
			if it.Status != "BATAL" {
				testIDs = append(testIDs, it.TestID)
			}
		}
		tests, err := repo.Tests(ctx, "", "", testIDs)
		if err != nil {
			return err
		}
		existing, err := repo.SpecimenList(ctx, id)
		if err != nil {
			return err
		}
		active := map[string]bool{}
		for _, sp := range existing {
			if sp.Status != "DITOLAK" && sp.Status != "DIBUANG" {
				active[sp.SpecimenType+"|"+deref(sp.ContainerType)] = true
			}
		}
		type need struct{ spec, cont string }
		var needs []need
		added := map[string]bool{}
		for _, t := range tests {
			spec := deref(t.SpecimenType)
			if spec == "" {
				spec = "Darah"
			}
			k := spec + "|" + deref(t.ContainerType)
			if active[k] || added[k] {
				continue
			}
			added[k] = true
			needs = append(needs, need{spec, deref(t.ContainerType)})
		}
		if len(needs) == 0 && o.Status == "SPESIMEN_DIAMBIL" {
			return response.Conflict("Semua spesimen sudah diambil")
		}
		sort.Slice(needs, func(i, j int) bool { return needs[i].spec < needs[j].spec })
		now := time.Now()
		seq := len(existing)
		for _, n := range needs {
			seq++
			sp := &Specimen{OrderID: id, SpecimenBarcode: fmt.Sprintf("%s-%02d", o.OrderNo, seq), SpecimenType: n.spec,
				CollectedAt: &now, CollectedBy: &st.EmployeeID, Status: "DIAMBIL"}
			if n.cont != "" {
				c := n.cont
				sp.ContainerType = &c
			}
			if err := repo.CreateSpecimen(ctx, sp); err != nil {
				return err
			}
		}
		o.Status = "SPESIMEN_DIAMBIL"
		return repo.SaveOrder(ctx, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (s *service) ReceiveSpecimen(ctx context.Context, barcode string, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	var orderID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sp, err := repo.SpecimenByBarcode(ctx, strings.TrimSpace(barcode))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NewError(404, "Barcode spesimen tidak ditemukan")
			}
			return err
		}
		orderID = sp.OrderID
		o, err := repo.GetOrder(ctx, sp.OrderID, true)
		if err != nil {
			return err
		}
		if o.Status == "BATAL" {
			return response.Conflict("Order sudah dibatalkan")
		}
		if sp.Status == "DITERIMA" {
			return response.Conflict("Spesimen " + sp.SpecimenBarcode + " sudah diterima")
		}
		if sp.Status != "DIAMBIL" {
			return response.Conflict("Spesimen berstatus " + sp.Status)
		}
		now := time.Now()
		sp.Status, sp.ReceivedAt, sp.ReceivedBy = "DITERIMA", &now, &st.EmployeeID
		if err := repo.SaveSpecimen(ctx, sp); err != nil {
			return err
		}
		all, err := repo.SpecimenList(ctx, o.ID)
		if err != nil {
			return err
		}
		pending := false
		for _, x := range all {
			if x.Status == "DIAMBIL" || x.Status == "MENUNGGU" {
				pending = true
			}
		}
		if !pending && (o.Status == "SPESIMEN_DIAMBIL" || o.Status == "DIORDER") {
			o.Status = "DITERIMA_LAB"
			return repo.SaveOrder(ctx, o)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, orderID)
}

func (s *service) RejectSpecimen(ctx context.Context, specimenID int64, reason string) (*OrderDetail, error) {
	reason = strings.TrimSpace(reason)
	var orderID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sp, err := repo.GetSpecimen(ctx, specimenID)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		orderID = sp.OrderID
		if sp.Status != "DIAMBIL" && sp.Status != "DITERIMA" {
			return response.Conflict("Spesimen berstatus " + sp.Status + " tidak dapat ditolak")
		}
		o, err := repo.GetOrder(ctx, sp.OrderID, true)
		if err != nil {
			return err
		}
		if o.Status == "HASIL_TERSEDIA" || o.Status == "DIVALIDASI" || o.Status == "BATAL" {
			return response.Conflict("Order berstatus " + o.Status)
		}
		sp.Status, sp.RejectionReason = "DITOLAK", &reason
		if err := repo.SaveSpecimen(ctx, sp); err != nil {
			return err
		}
		// spesimen harus diambil ulang
		o.Status = "DIORDER"
		return repo.SaveOrder(ctx, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, orderID)
}

// recompute menyelaraskan status order dari status item.
func recompute(ctx context.Context, repo Repository, o *Order) error {
	items, err := repo.Items(ctx, o.ID)
	if err != nil {
		return err
	}
	total, ready, valid, progress := 0, 0, 0, 0
	for _, it := range items {
		if it.Status == "BATAL" {
			continue
		}
		total++
		switch it.Status {
		case "DIVALIDASI":
			valid++
			ready++
		case "HASIL_TERSEDIA":
			ready++
		case "DIPROSES":
			progress++
		}
	}
	switch {
	case total > 0 && valid == total:
		o.Status = "DIVALIDASI"
	case total > 0 && ready == total:
		o.Status = "HASIL_TERSEDIA"
	case ready > 0 || progress > 0:
		o.Status = "DIPROSES"
	}
	return repo.SaveOrder(ctx, o)
}

func requireReceived(o *Order) error {
	switch o.Status {
	case "DITERIMA_LAB", "DIPROSES", "HASIL_TERSEDIA", "DIVALIDASI":
		return nil
	}
	return response.Conflict("Hasil hanya dapat diinput setelah spesimen diterima laboratorium (status: " + o.Status + ")")
}

func (s *service) SaveResults(ctx context.Context, id int64, req ResultsRequest, userID int64) (*OrderDetail, error) {
	if _, err := clinical.CurrentStaff(ctx, s.db, userID); err != nil {
		return nil, err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		o, err := repo.GetOrder(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if err := requireReceived(o); err != nil {
			return err
		}
		row, age, err := repo.OrderRow(ctx, id)
		if err != nil {
			return err
		}
		items, err := repo.Items(ctx, id)
		if err != nil {
			return err
		}
		itemByID := map[int64]itemInfo{}
		var testIDs []int64
		for _, it := range items {
			itemByID[it.ID] = it
			testIDs = append(testIDs, it.TestID)
		}
		params, err := repo.Parameters(ctx, testIDs)
		if err != nil {
			return err
		}
		paramByID := map[int64]ParameterRow{}
		var paramIDs []int64
		for _, p := range params {
			paramByID[p.ID] = p
			paramIDs = append(paramIDs, p.ID)
		}
		ranges, err := repo.RefRanges(ctx, paramIDs)
		if err != nil {
			return err
		}
		rangeBy := map[int64][]refRange{}
		for _, r := range ranges {
			rangeBy[r.ParameterID] = append(rangeBy[r.ParameterID], r)
		}
		specimens, err := repo.SpecimenList(ctx, id)
		if err != nil {
			return err
		}
		var specimenID *int64
		for i := range specimens {
			if specimens[i].Status == "DITERIMA" {
				specimenID = &specimens[i].ID
				break
			}
		}
		touched := map[int64]bool{}
		now := time.Now()
		for _, in := range req.Results {
			it, ok := itemByID[in.OrderItemID]
			if !ok {
				return response.Unprocessable("Item order tidak ditemukan", map[string]string{"order_item_id": fmt.Sprint(in.OrderItemID)})
			}
			if it.Status == "BATAL" {
				return response.Conflict(it.TestName + " sudah dibatalkan")
			}
			if kindOf(it.Discipline) != "PARAMETER" {
				return response.Conflict(it.TestName + " diisi melalui form kultur/PA")
			}
			p, ok := paramByID[in.ParameterID]
			if !ok || p.TestID != it.TestID {
				return response.Unprocessable("Parameter tidak sesuai pemeriksaan", map[string]string{"parameter_id": fmt.Sprint(in.ParameterID)})
			}
			if strings.TrimSpace(in.Value) == "" {
				continue
			}
			ev, err := evaluate(p, rangeBy[p.ID], row.Gender, age, in.Value)
			if err != nil {
				return err
			}
			res, err := repo.GetResult(ctx, it.ID, p.ID, true)
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if res == nil {
				res = &Result{OrderItemID: it.ID, ParameterID: p.ID, Status: "PRELIMINARY"}
			} else if res.ResultValue != nil && *res.ResultValue == ev.value {
				continue
			} else if res.Status == "FINAL" || res.ValidatedAt != nil {
				// koreksi hasil tervalidasi: wajib validasi ulang
				res.Status, res.ValidatedAt, res.ValidatedBy = "DIKOREKSI", nil, nil
			}
			res.SpecimenID, res.ResultValue, res.ResultNumeric, res.Unit = specimenID, &ev.value, ev.numeric, p.Unit
			res.ReferenceText, res.Flag, res.ResultAt = ev.ref, ev.flag, now
			if ev.critical != res.IsCritical {
				res.CriticalNotifiedAt = nil
			}
			res.IsCritical = ev.critical
			if err := repo.SaveResult(ctx, res); err != nil {
				return err
			}
			touched[it.ID] = true
		}
		if len(touched) == 0 {
			return response.Unprocessable("Tidak ada hasil baru yang diisi", map[string]string{"results": "Isi minimal satu nilai"})
		}
		// status item: lengkap semua parameter -> HASIL_TERSEDIA
		var itemIDs []int64
		for id := range touched {
			itemIDs = append(itemIDs, id)
		}
		results, err := repo.Results(ctx, itemIDs)
		if err != nil {
			return err
		}
		filled := map[int64]int{}
		for _, r := range results {
			if r.ResultValue != nil && *r.ResultValue != "" {
				filled[r.OrderItemID]++
			}
		}
		var done, partial []int64
		for id := range touched {
			n := 0
			for _, p := range params {
				if p.TestID == itemByID[id].TestID {
					n++
				}
			}
			if filled[id] >= n {
				done = append(done, id)
			} else {
				partial = append(partial, id)
			}
		}
		if err := repo.SetItemStatus(ctx, done, "HASIL_TERSEDIA"); err != nil {
			return err
		}
		if err := repo.SetItemStatus(ctx, partial, "DIPROSES"); err != nil {
			return err
		}
		return recompute(ctx, repo, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func (s *service) NotifyCritical(ctx context.Context, resultID int64) (*OrderDetail, error) {
	var orderID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		res, err := repo.GetResultByID(ctx, resultID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		it, err := repo.GetItem(ctx, res.OrderItemID, false)
		if err != nil {
			return err
		}
		orderID = it.OrderID
		if !res.IsCritical {
			return response.Conflict("Hasil ini bukan nilai kritis")
		}
		if res.CriticalNotifiedAt != nil {
			return response.Conflict("Nilai kritis sudah dilaporkan")
		}
		now := time.Now()
		res.CriticalNotifiedAt = &now
		return repo.SaveResult(ctx, res)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, orderID)
}

// Validate: dokter/analis penanggung jawab memvalidasi seluruh hasil; nilai kritis wajib sudah dilaporkan.
func (s *service) Validate(ctx context.Context, id int64, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	// Validator: analis lab penanggung jawab atau dokter Sp.PK/Sp.PA; dokter klinisi lain tidak boleh memvalidasi.
	if st.DoctorID != nil {
		var isPath bool
		if err := s.db.WithContext(ctx).Raw("SELECT is_pathologist FROM doctors WHERE id = ?", *st.DoctorID).Scan(&isPath).Error; err != nil {
			return nil, err
		}
		if !isPath {
			return nil, response.NewError(403, "Validasi hasil hanya oleh analis penanggung jawab atau dokter spesialis patologi")
		}
	} else if st.Profession != "ANALIS_LAB" {
		return nil, response.NewError(403, "Validasi hasil hanya oleh analis penanggung jawab atau dokter spesialis patologi")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		o, err := repo.GetOrder(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if o.Status != "HASIL_TERSEDIA" {
			return response.Conflict("Validasi hanya untuk order dengan hasil lengkap (status: " + o.Status + ")")
		}
		items, err := repo.Items(ctx, id)
		if err != nil {
			return err
		}
		var itemIDs []int64
		var golda *itemInfo
		for i, it := range items {
			if it.Status == "BATAL" {
				continue
			}
			if it.Status != "HASIL_TERSEDIA" && it.Status != "DIVALIDASI" {
				return response.Conflict(it.TestName + " belum lengkap")
			}
			itemIDs = append(itemIDs, it.ID)
			if it.TestCode == "GOLDA" {
				golda = &items[i]
			}
		}
		results, err := repo.Results(ctx, itemIDs)
		if err != nil {
			return err
		}
		now := time.Now()
		var abo, rh *string
		for i := range results {
			r := &results[i]
			if r.IsCritical && r.CriticalNotifiedAt == nil {
				return response.Conflict("Ada nilai kritis yang belum dilaporkan ke DPJP/perawat ruangan")
			}
			if r.ValidatedAt == nil {
				if r.Status == "PRELIMINARY" {
					r.Status = "FINAL"
				}
				r.ValidatedAt, r.ValidatedBy = &now, &st.EmployeeID
				if err := repo.SaveResult(ctx, r); err != nil {
					return err
				}
			}
			if golda != nil && r.OrderItemID == golda.ID && r.ResultValue != nil {
				v := *r.ResultValue
				switch v {
				case "A", "B", "AB", "O":
					abo = &v
				case "+", "-":
					rh = &v
				}
			}
		}
		if err := repo.SetItemStatus(ctx, itemIDs, "DIVALIDASI"); err != nil {
			return err
		}
		if golda != nil {
			if err := repo.UpdatePatientBlood(ctx, o.PatientID, abo, rh); err != nil {
				return err
			}
		}
		o.Status = "DIVALIDASI"
		return repo.SaveOrder(ctx, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func (s *service) itemForEntry(ctx context.Context, repo Repository, itemID int64, kind string) (*itemInfo, *Order, error) {
	it, err := repo.GetItem(ctx, itemID, true)
	if err != nil {
		return nil, nil, clinical.NotFoundOr(err)
	}
	if kindOf(it.Discipline) != kind {
		return nil, nil, response.Conflict(it.TestName + " bukan pemeriksaan " + kind)
	}
	if it.Status == "BATAL" || it.Status == "DIVALIDASI" {
		return nil, nil, response.Conflict(it.TestName + " berstatus " + it.Status)
	}
	o, err := repo.GetOrder(ctx, it.OrderID, true)
	if err != nil {
		return nil, nil, err
	}
	if err := requireReceived(o); err != nil {
		return nil, nil, err
	}
	return it, o, nil
}

func (s *service) SaveCulture(ctx context.Context, itemID int64, req CultureRequest, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if req.GrowthStatus != "TUMBUH" && len(req.Sensitivities) > 0 {
		return nil, response.Unprocessable("Uji kepekaan hanya untuk kultur yang tumbuh", map[string]string{"sensitivities": "Kosongkan"})
	}
	if req.GrowthStatus == "TUMBUH" && clinical.Clean(req.Organism) == nil {
		return nil, response.Unprocessable("Nama organisme wajib diisi", map[string]string{"organism": "Wajib diisi"})
	}
	var orderID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		it, o, err := s.itemForEntry(ctx, repo, itemID, "KULTUR")
		if err != nil {
			return err
		}
		orderID = o.ID
		list, err := repo.Cultures(ctx, []int64{it.ID})
		if err != nil {
			return err
		}
		c := &Culture{OrderItemID: it.ID}
		if len(list) > 0 {
			c = &list[0]
		}
		gs := req.GrowthStatus
		c.SpecimenSource, c.GramStain, c.Organism = clinical.Clean(req.SpecimenSource), clinical.Clean(req.GramStain), clinical.Clean(req.Organism)
		c.ColonyCount, c.GrowthStatus, c.IsMdro = clinical.Clean(req.ColonyCount), &gs, req.IsMdro
		if gs != "TUMBUH" {
			c.Organism, c.IsMdro = nil, false
		}
		status := "DIPROSES"
		if gs != "BELUM_FINAL" {
			now := time.Now()
			c.ReportedAt, c.ValidatedBy, status = &now, &st.EmployeeID, "HASIL_TERSEDIA"
		}
		sens := make([]Sensitivity, 0, len(req.Sensitivities))
		seen := map[string]bool{}
		for _, x := range req.Sensitivities {
			name := strings.TrimSpace(x.Antibiotic)
			if seen[strings.ToLower(name)] {
				return response.Unprocessable("Antibiotik ganda: "+name, map[string]string{"sensitivities": "Duplikat"})
			}
			seen[strings.ToLower(name)] = true
			sens = append(sens, Sensitivity{Antibiotic: name, MicValue: clinical.Clean(x.MicValue), ZoneMm: x.ZoneMm, Interpretation: x.Interpretation})
		}
		if err := repo.SaveCulture(ctx, c, sens); err != nil {
			return err
		}
		if err := repo.SetItemStatus(ctx, []int64{it.ID}, status); err != nil {
			return err
		}
		return recompute(ctx, repo, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, orderID)
}

func (s *service) SavePathology(ctx context.Context, itemID int64, req PathologyRequest, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	var orderID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		it, o, err := s.itemForEntry(ctx, repo, itemID, "PA")
		if err != nil {
			return err
		}
		orderID = o.ID
		p, err := repo.GetPathology(ctx, it.ID, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if p == nil {
			p = &Pathology{OrderItemID: it.ID, Status: "DRAFT"}
		} else if p.Status == "FINAL" {
			return response.Conflict("Laporan PA sudah ditandatangani")
		}
		p.SpecimenSite, p.Macroscopic = clinical.Clean(req.SpecimenSite), clinical.Clean(req.Macroscopic)
		p.Microscopic, p.Conclusion = clinical.Clean(req.Microscopic), clinical.Clean(req.Conclusion)
		if st.DoctorID != nil && p.PathologistID == nil {
			p.PathologistID = st.DoctorID
		}
		if err := repo.SavePathology(ctx, p); err != nil {
			return err
		}
		if err := repo.SetItemStatus(ctx, []int64{it.ID}, "DIPROSES"); err != nil {
			return err
		}
		return recompute(ctx, repo, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, orderID)
}

// SignPathology: hanya dokter Sp.PA (doctors.is_pathologist) yang menandatangani laporan PA.
func (s *service) SignPathology(ctx context.Context, itemID int64, userID int64) (*OrderDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(true); err != nil {
		return nil, err
	}
	var isPA bool
	if err := s.db.WithContext(ctx).Raw("SELECT is_pathologist FROM doctors WHERE id = ?", *st.DoctorID).Scan(&isPA).Error; err != nil {
		return nil, err
	}
	if !isPA {
		return nil, response.NewError(403, "Laporan PA hanya dapat ditandatangani dokter spesialis patologi anatomi")
	}
	var orderID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		it, o, err := s.itemForEntry(ctx, repo, itemID, "PA")
		if err != nil {
			return err
		}
		orderID = o.ID
		p, err := repo.GetPathology(ctx, it.ID, true)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Conflict("Laporan PA belum dibuat")
			}
			return err
		}
		if p.Status == "FINAL" {
			return response.Conflict("Laporan PA sudah ditandatangani")
		}
		if p.Conclusion == nil || p.Microscopic == nil {
			return response.Unprocessable("Mikroskopis dan kesimpulan wajib diisi", map[string]string{"conclusion": "Wajib diisi"})
		}
		now := time.Now()
		p.Status, p.SignedAt, p.PathologistID = "FINAL", &now, st.DoctorID
		if err := repo.SavePathology(ctx, p); err != nil {
			return err
		}
		if err := repo.SetItemStatus(ctx, []int64{it.ID}, "HASIL_TERSEDIA"); err != nil {
			return err
		}
		return recompute(ctx, repo, o)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, orderID)
}

// ------------------------------------------------------------ bank darah

var screeningKeys = []string{"HIV", "HBSAG", "HCV", "SIFILIS"}

func toBagRow(b BloodBag) BagRow {
	row := BagRow{BloodBag: b, Screening: json.RawMessage("{}")}
	if b.ScreeningResult != nil && *b.ScreeningResult != "" {
		row.Screening = json.RawMessage(*b.ScreeningResult)
	}
	row.DaysToExpiry = response.DaysBetween(response.Today(), b.ExpiryDate)
	return row
}

func (s *service) Stock(ctx context.Context) ([]StockRow, error) {
	if err := s.repo.ExpireBags(ctx); err != nil {
		return nil, err
	}
	rows, err := s.repo.Stock(ctx)
	if rows == nil {
		rows = []StockRow{}
	}
	return rows, err
}

func (s *service) Bags(ctx context.Context, q BagQuery) ([]BagRow, error) {
	if err := s.repo.ExpireBags(ctx); err != nil {
		return nil, err
	}
	q.Search = strings.TrimSpace(q.Search)
	bags, err := s.repo.Bags(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]BagRow, 0, len(bags))
	for _, b := range bags {
		out = append(out, toBagRow(b))
	}
	return out, nil
}

func (s *service) ReceiveBag(ctx context.Context, req BagRequest) (*BagRow, error) {
	collected, err := response.ParseDate("collected_date", req.CollectedDate)
	if err != nil {
		return nil, err
	}
	expiry, err := response.ParseDate("expiry_date", req.ExpiryDate)
	if err != nil {
		return nil, err
	}
	if expiry.Before(response.Today()) {
		return nil, response.Unprocessable("Kantong sudah kedaluwarsa", map[string]string{"expiry_date": "Kedaluwarsa"})
	}
	if expiry.Before(collected) {
		return nil, response.Unprocessable("Tanggal kedaluwarsa harus ≥ tanggal aftap", map[string]string{"expiry_date": "Tidak valid"})
	}
	if collected.After(response.Today()) {
		return nil, response.Unprocessable("Tanggal aftap tidak boleh di masa depan", map[string]string{"collected_date": "Tidak valid"})
	}
	screen := map[string]string{}
	fields := map[string]string{}
	for k, v := range req.Screening {
		screen[strings.ToUpper(strings.TrimSpace(k))] = strings.ToUpper(strings.TrimSpace(v))
	}
	for _, k := range screeningKeys {
		switch screen[k] {
		case "NR":
		case "R":
			fields["screening."+k] = "Reaktif"
		default:
			fields["screening."+k] = "Wajib NR/R"
		}
	}
	for k, v := range screen {
		if v != "NR" && v != "R" {
			fields["screening."+k] = "Wajib NR/R"
		}
	}
	if len(fields) > 0 {
		return nil, response.Unprocessable("Hasil skrining IMLTD tidak lengkap atau reaktif; kantong reaktif tidak boleh masuk stok", fields)
	}
	raw, _ := json.Marshal(screen)
	sr := string(raw)
	source := strings.TrimSpace(req.SourceName)
	if source == "" {
		source = "UTD PMI"
	}
	price := decimal.Zero
	if req.UnitPrice != nil {
		if req.UnitPrice.IsNegative() {
			return nil, response.Unprocessable("Harga tidak valid", map[string]string{"unit_price": "Tidak boleh negatif"})
		}
		price = req.UnitPrice.Round(2)
	}
	b := &BloodBag{BagNo: strings.ToUpper(strings.TrimSpace(req.BagNo)), AboGroup: req.AboGroup, Rhesus: req.Rhesus, Component: req.Component,
		VolumeMl: req.VolumeMl, SourceName: source, CollectedDate: collected, ExpiryDate: expiry, ReceivedAt: time.Now(),
		StorageLocation: clinical.Clean(req.StorageLocation), UnitPrice: price, ScreeningResult: &sr, Status: "TERSEDIA"}
	if err := s.repo.CreateBag(ctx, b); err != nil {
		if _, ok := dberr.UniqueViolation(err); ok {
			return nil, response.Conflict("Nomor kantong " + b.BagNo + " sudah terdaftar")
		}
		return nil, err
	}
	row := toBagRow(*b)
	return &row, nil
}

func (s *service) DiscardBag(ctx context.Context, id int64, req DiscardRequest) (*BagRow, error) {
	var out BagRow
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		b, err := repo.GetBag(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if b.Status != "TERSEDIA" && b.Status != "KEDALUWARSA" && b.Status != "DIKEMBALIKAN" {
			return response.Conflict("Kantong berstatus " + b.Status + " tidak dapat dimusnahkan")
		}
		b.Status = req.Status
		if err := repo.SaveBag(ctx, b); err != nil {
			return err
		}
		out = toBagRow(*b)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *service) BloodRequests(ctx context.Context, status, search string) ([]BloodRequestRow, error) {
	rows, err := s.repo.BloodRequests(ctx, status, strings.TrimSpace(search))
	if rows == nil {
		rows = []BloodRequestRow{}
	}
	return rows, err
}

func (s *service) BloodRequestDetail(ctx context.Context, id int64) (*BloodRequestDetail, error) {
	row, err := s.repo.BloodRequestRow(ctx, id)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	d := &BloodRequestDetail{BloodRequestRow: *row}
	if d.Crossmatches, err = s.repo.Crossmatches(ctx, id); err != nil {
		return nil, err
	}
	if d.Transfusions, err = s.repo.Transfusions(ctx, id); err != nil {
		return nil, err
	}
	if d.Crossmatches == nil {
		d.Crossmatches = []CrossmatchRow{}
	}
	if d.Transfusions == nil {
		d.Transfusions = []TransfusionRow{}
	}
	return d, nil
}

func (s *service) CreateBloodRequest(ctx context.Context, req BloodRequestInput, userID int64) (*BloodRequestDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := clinical.GetRegistration(ctx, tx, req.RegistrationID, true)
		if err != nil {
			return err
		}
		if reg.Status == "BATAL" || reg.Status == "SELESAI" || reg.Status == "PULANG" {
			return response.Conflict("Kunjungan sudah ditutup (" + reg.Status + ")")
		}
		abo, rh, err := repo.PatientBlood(ctx, reg.PatientID)
		if err != nil {
			return err
		}
		if req.PatientAbo != nil && abo != nil && *abo != "" && *abo != *req.PatientAbo {
			return response.Conflict("Golongan darah berbeda dengan data pasien (" + *abo + "); periksa ulang identitas & GOLDA")
		}
		if req.PatientRhesus != nil && rh != nil && *rh != "" && *rh != *req.PatientRhesus {
			return response.Conflict("Rhesus berbeda dengan data pasien (" + *rh + ")")
		}
		if req.PatientAbo != nil {
			abo = req.PatientAbo
		}
		if req.PatientRhesus != nil {
			rh = req.PatientRhesus
		}
		no, err := docnumber.Daily(ctx, tx, "BLOOD_REQUEST", "BDR", time.Now(), 4)
		if err != nil {
			return err
		}
		br := &BloodRequest{RequestNo: no, RegistrationID: reg.ID, PatientID: reg.PatientID, RequestedBy: &st.EmployeeID, PatientAbo: abo,
			PatientRhesus: rh, Component: req.Component, QtyBags: req.QtyBags, Urgency: req.Urgency, Indication: clinical.Clean(req.Indication),
			HbValue: req.HbValue, Status: "DIAJUKAN", RequestedAt: time.Now()}
		if err := repo.CreateBloodRequest(ctx, br); err != nil {
			return err
		}
		id = br.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.BloodRequestDetail(ctx, id)
}

// donorGroups mengembalikan golongan ABO & Rh donor yang kompatibel dengan resipien untuk komponen tertentu.
func donorGroups(component, abo, rh string) ([]string, []string) {
	var abos []string
	switch component {
	case "FFP", "LP", "CRYO", "AHF":
		abos = map[string][]string{"O": {"O", "A", "B", "AB"}, "A": {"A", "AB"}, "B": {"B", "AB"}, "AB": {"AB"}}[abo]
		return abos, []string{"+", "-"}
	case "WB":
		abos = []string{abo}
	default: // PRC, WE, LEUKO_POOR, TC
		abos = map[string][]string{"O": {"O"}, "A": {"A", "O"}, "B": {"B", "O"}, "AB": {"AB", "A", "B", "O"}}[abo]
	}
	rhs := []string{"+", "-"}
	if rh == "-" {
		rhs = []string{"-"}
	}
	return abos, rhs
}

func (s *service) CompatibleBags(ctx context.Context, requestID int64) ([]BagRow, error) {
	if err := s.repo.ExpireBags(ctx); err != nil {
		return nil, err
	}
	br, err := s.repo.GetBloodRequest(ctx, requestID, false)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	if br.PatientAbo == nil || br.PatientRhesus == nil {
		return nil, response.Conflict("Golongan darah/rhesus pasien belum diketahui; lakukan pemeriksaan GOLDA terlebih dahulu")
	}
	abos, rhs := donorGroups(br.Component, *br.PatientAbo, *br.PatientRhesus)
	bags, err := s.repo.CompatibleBags(ctx, br.Component, abos, rhs)
	if err != nil {
		return nil, err
	}
	// golongan identik didahulukan, lalu FEFO
	sort.SliceStable(bags, func(i, j int) bool {
		ii, jj := bags[i].AboGroup == *br.PatientAbo, bags[j].AboGroup == *br.PatientAbo
		if ii != jj {
			return ii
		}
		return bags[i].ExpiryDate.Before(bags[j].ExpiryDate)
	})
	out := make([]BagRow, 0, len(bags))
	for _, b := range bags {
		out = append(out, toBagRow(b))
	}
	return out, nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (s *service) refreshRequestStatus(ctx context.Context, repo Repository, br *BloodRequest) error {
	rows, err := repo.Crossmatches(ctx, br.ID)
	if err != nil {
		return err
	}
	reserved, issued, transfused := 0, 0, 0
	for _, c := range rows {
		if !c.IsCompatible {
			continue
		}
		switch c.BagStatus {
		case "DICADANGKAN":
			reserved++
		case "DIKELUARKAN":
			issued++
		case "DITRANSFUSIKAN":
			transfused++
		}
	}
	switch {
	case issued > 0:
		br.Status = "DIKELUARKAN"
	case transfused > 0 && reserved == 0:
		br.Status = "SELESAI"
	case reserved+transfused >= int(br.QtyBags):
		br.Status = "SIAP"
	case len(rows) > 0:
		br.Status = "CROSSMATCH"
	}
	return repo.SaveBloodRequest(ctx, br)
}

func (s *service) Crossmatch(ctx context.Context, requestID int64, req CrossmatchInput, userID int64) (*BloodRequestDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		br, err := repo.GetBloodRequest(ctx, requestID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if br.Status != "DIAJUKAN" && br.Status != "CROSSMATCH" && br.Status != "SIAP" {
			return response.Conflict("Permintaan berstatus " + br.Status)
		}
		if br.PatientAbo == nil || br.PatientRhesus == nil {
			return response.Conflict("Golongan darah/rhesus pasien belum diketahui")
		}
		b, err := repo.GetBag(ctx, req.BloodBagID, true)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Kantong tidak ditemukan", map[string]string{"blood_bag_id": "Tidak ditemukan"})
			}
			return err
		}
		if b.Status != "TERSEDIA" {
			return response.Conflict("Kantong " + b.BagNo + " berstatus " + b.Status)
		}
		if b.ExpiryDate.Before(response.Today()) {
			return response.Conflict("Kantong " + b.BagNo + " sudah kedaluwarsa")
		}
		if b.Component != br.Component {
			return response.Conflict("Komponen kantong (" + b.Component + ") tidak sesuai permintaan (" + br.Component + ")")
		}
		abos, rhs := donorGroups(br.Component, *br.PatientAbo, *br.PatientRhesus)
		if !contains(abos, b.AboGroup) || !contains(rhs, b.Rhesus) {
			return response.Conflict(fmt.Sprintf("Golongan kantong %s%s tidak kompatibel dengan pasien %s%s", b.AboGroup, b.Rhesus, *br.PatientAbo, *br.PatientRhesus))
		}
		if _, err := repo.GetCrossmatch(ctx, br.ID, b.ID); err == nil {
			return response.Conflict("Kantong ini sudah di-crossmatch untuk permintaan ini")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := time.Now()
		valid := now.Add(72 * time.Hour)
		c := &Crossmatch{RequestID: br.ID, BloodBagID: b.ID, MajorResult: req.MajorResult, MinorResult: req.MinorResult,
			AutoControl: req.AutoControl, TestedBy: &st.EmployeeID, TestedAt: now, ValidUntil: &valid}
		if err := repo.SaveCrossmatch(ctx, c); err != nil {
			return err
		}
		if req.MajorResult == "COMPATIBLE" && req.MinorResult == "COMPATIBLE" {
			b.Status = "DICADANGKAN"
			if err := repo.SaveBag(ctx, b); err != nil {
				return err
			}
		}
		return s.refreshRequestStatus(ctx, repo, br)
	})
	if err != nil {
		return nil, err
	}
	return s.BloodRequestDetail(ctx, requestID)
}

func (s *service) Issue(ctx context.Context, requestID int64, req IssueRequest) (*BloodRequestDetail, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		br, err := repo.GetBloodRequest(ctx, requestID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if br.Status != "SIAP" && br.Status != "CROSSMATCH" && br.Status != "DIKELUARKAN" {
			return response.Conflict("Permintaan berstatus " + br.Status)
		}
		now := time.Now()
		for _, bagID := range req.BloodBagIDs {
			c, err := repo.GetCrossmatch(ctx, br.ID, bagID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return response.Conflict(fmt.Sprintf("Kantong #%d belum di-crossmatch untuk permintaan ini", bagID))
				}
				return err
			}
			if c.MajorResult != "COMPATIBLE" || c.MinorResult != "COMPATIBLE" {
				return response.Conflict(fmt.Sprintf("Kantong #%d tidak kompatibel", bagID))
			}
			if c.ValidUntil != nil && c.ValidUntil.Before(now) {
				return response.Conflict(fmt.Sprintf("Hasil crossmatch kantong #%d sudah lewat 72 jam; ulangi crossmatch", bagID))
			}
			b, err := repo.GetBag(ctx, bagID, true)
			if err != nil {
				return err
			}
			if b.Status != "DICADANGKAN" {
				return response.Conflict("Kantong " + b.BagNo + " berstatus " + b.Status)
			}
			if b.ExpiryDate.Before(response.Today()) {
				return response.Conflict("Kantong " + b.BagNo + " sudah kedaluwarsa")
			}
			b.Status = "DIKELUARKAN"
			if err := repo.SaveBag(ctx, b); err != nil {
				return err
			}
		}
		return s.refreshRequestStatus(ctx, repo, br)
	})
	if err != nil {
		return nil, err
	}
	return s.BloodRequestDetail(ctx, requestID)
}

func (s *service) Transfuse(ctx context.Context, requestID int64, req TransfusionRequest, userID int64) (*BloodRequestDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	start, err := clinical.ParseTime("started_at", req.StartedAt)
	if err != nil {
		return nil, err
	}
	var end *time.Time
	if req.EndedAt != nil && strings.TrimSpace(*req.EndedAt) != "" {
		e, err := clinical.ParseTime("ended_at", req.EndedAt)
		if err != nil {
			return nil, err
		}
		if e.Before(start) {
			return nil, response.Unprocessable("Waktu selesai harus setelah mulai", map[string]string{"ended_at": "Tidak valid"})
		}
		end = &e
	}
	if req.VerifiedBy != nil && *req.VerifiedBy == st.EmployeeID {
		return nil, response.Unprocessable("Verifikator kedua harus petugas lain (double check)", map[string]string{"verified_by": "Harus berbeda"})
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		br, err := repo.GetBloodRequest(ctx, requestID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if _, err := repo.GetCrossmatch(ctx, br.ID, req.BloodBagID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Conflict("Kantong bukan milik permintaan ini")
			}
			return err
		}
		b, err := repo.GetBag(ctx, req.BloodBagID, true)
		if err != nil {
			return err
		}
		if b.Status != "DIKELUARKAN" {
			return response.Conflict("Hanya kantong yang sudah dikeluarkan BDRS yang dapat ditransfusikan (status: " + b.Status + ")")
		}
		vol := req.VolumeGivenMl
		if vol != nil && *vol > b.VolumeMl {
			return response.Unprocessable("Volume melebihi isi kantong", map[string]string{"volume_given_ml": fmt.Sprintf("Maks %d mL", b.VolumeMl)})
		}
		t := &Transfusion{RequestID: &br.ID, BloodBagID: b.ID, RegistrationID: br.RegistrationID, PatientID: br.PatientID, StartedAt: start,
			EndedAt: end, VolumeGivenMl: vol, Reaction: clinical.Clean(req.Reaction), AdministeredBy: &st.EmployeeID, VerifiedBy: req.VerifiedBy}
		if err := repo.CreateTransfusion(ctx, t); err != nil {
			if dberr.IsForeignKeyViolation(err) {
				return response.Unprocessable("Verifikator tidak ditemukan", map[string]string{"verified_by": "Tidak ditemukan"})
			}
			return err
		}
		b.Status = "DITRANSFUSIKAN"
		if err := repo.SaveBag(ctx, b); err != nil {
			return err
		}
		if vol != nil {
			if err := repo.AddFluidIntake(ctx, br.RegistrationID, br.PatientID, start, *vol, "Transfusi "+b.Component+" "+b.BagNo, st.EmployeeID); err != nil {
				return err
			}
		}
		return s.refreshRequestStatus(ctx, repo, br)
	})
	if err != nil {
		return nil, err
	}
	return s.BloodRequestDetail(ctx, requestID)
}

func (s *service) CancelBloodRequest(ctx context.Context, requestID int64) (*BloodRequestDetail, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		br, err := repo.GetBloodRequest(ctx, requestID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if br.Status == "DIKELUARKAN" || br.Status == "SELESAI" || br.Status == "BATAL" {
			return response.Conflict("Permintaan berstatus " + br.Status + " tidak dapat dibatalkan")
		}
		rows, err := repo.Crossmatches(ctx, br.ID)
		if err != nil {
			return err
		}
		for _, c := range rows {
			if c.BagStatus == "DICADANGKAN" {
				b, err := repo.GetBag(ctx, c.BloodBagID, true)
				if err != nil {
					return err
				}
				b.Status = "TERSEDIA"
				if err := repo.SaveBag(ctx, b); err != nil {
					return err
				}
			}
		}
		br.Status = "BATAL"
		return repo.SaveBloodRequest(ctx, br)
	})
	if err != nil {
		return nil, err
	}
	return s.BloodRequestDetail(ctx, requestID)
}

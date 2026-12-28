package accounting_engine

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultCostCenterCode = "CC-UMUM"
	fallbackRevenueCode   = "4.1.13"
)

// Engine adalah Auto-Journal Engine. Aman dipakai bersamaan oleh banyak goroutine.
type Engine struct {
	db *gorm.DB
}

// New membuat Engine.
func New(db *gorm.DB) *Engine { return &Engine{db: db} }

// PostAutoJournal membuat (dan bila aturan auto_post, memposting) jurnal dari sebuah Event.
//
// Pemanggil biasanya memberikan tx dari db.Transaction() miliknya supaya jurnal ikut commit/rollback
// bersama transaksi bisnis (kasir, stok, dll). Jika tx nil, engine membuka transaksi sendiri.
// Idempotent: dokumen sumber yang sama (rule_code + source_ref_type + source_ref_id) tidak dijurnal dua kali.
func (e *Engine) PostAutoJournal(ctx context.Context, tx *gorm.DB, ev Event) (*Result, error) {
	if tx != nil {
		return e.postAuto(ctx, tx.WithContext(ctx), ev)
	}
	var res *Result
	err := e.db.WithContext(ctx).Transaction(func(inner *gorm.DB) error {
		r, err := e.postAuto(ctx, inner, ev)
		res = r
		return err
	})
	return res, err
}

func (e *Engine) postAuto(ctx context.Context, tx *gorm.DB, ev Event) (*Result, error) {
	if strings.TrimSpace(ev.RuleCode) == "" {
		return nil, errors.New("accounting_engine: RuleCode wajib diisi")
	}
	if ev.JournalDate.IsZero() {
		return nil, errors.New("accounting_engine: JournalDate wajib diisi")
	}
	for k, v := range ev.Amounts {
		if v.IsNegative() {
			return nil, fmt.Errorf("%w: %s=%s", ErrNegativeAmount, k, v.String())
		}
	}

	var rule ruleModel
	if err := tx.Where("rule_code = ? AND is_active = TRUE", ev.RuleCode).First(&rule).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrRuleNotFound, ev.RuleCode)
		}
		return nil, err
	}

	// Kunci advisory per dokumen sumber agar dua request bersamaan tidak membuat jurnal ganda.
	if ev.SourceRefID != 0 {
		key := fmt.Sprintf("%s|%s|%d", ev.RuleCode, ev.SourceRefType, ev.SourceRefID)
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", key).Error; err != nil {
			return nil, err
		}
		var existing journalModel
		err := tx.Where("rule_code = ? AND source_ref_type = ? AND source_ref_id = ? AND reversal_of_id IS NULL AND status <> 'REVERSED'",
			ev.RuleCode, ev.SourceRefType, ev.SourceRefID).First(&existing).Error
		if err == nil {
			return &Result{JournalID: existing.ID, JournalNo: existing.JournalNo, Status: existing.Status,
				TotalDebit: existing.TotalDebit, TotalCredit: existing.TotalCredit, Duplicate: true}, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	var ruleLines []ruleLineModel
	if err := tx.Where("rule_id = ?", rule.ID).Order("line_order").Find(&ruleLines).Error; err != nil {
		return nil, err
	}
	if len(ruleLines) == 0 {
		return nil, fmt.Errorf("%w: %s tidak memiliki baris", ErrRuleNotFound, ev.RuleCode)
	}

	rs := newResolver(tx)
	var lines []journalLineModel
	for _, rl := range ruleLines {
		built, err := rs.buildLines(rl, ev)
		if err != nil {
			return nil, fmt.Errorf("rule %s baris %d: %w", ev.RuleCode, rl.LineOrder, err)
		}
		lines = append(lines, built...)
	}
	lines = dropZero(lines)
	if err := validateBalanced(lines); err != nil {
		return nil, fmt.Errorf("rule %s: %w", ev.RuleCode, err)
	}

	periodID, err := openPeriod(tx, ev.JournalDate)
	if err != nil {
		return nil, err
	}

	module := ev.SourceModule
	rc := ev.RuleCode
	j := journalModel{
		JournalDate: dateOnly(ev.JournalDate),
		PeriodID:    periodID,
		JournalType: "OTOMATIS",
		RuleCode:    &rc,
		Description: ev.Description,
		Status:      "DRAFT",
		CreatedBy:   ev.UserID,
	}
	if module != "" {
		j.SourceModule = &module
	}
	if ev.SourceRefType != "" {
		t := ev.SourceRefType
		j.SourceRefType = &t
	}
	if ev.SourceRefID != 0 {
		id := ev.SourceRefID
		j.SourceRefID = &id
	}
	if j.Description == "" {
		j.Description = fmt.Sprintf("Auto-jurnal %s", ev.RuleCode)
	}

	return e.persist(tx, &j, lines, rule.AutoPost, ev.UserID)
}

// PostManualJournal membuat jurnal manual/penyesuaian dengan validasi debit = kredit.
func (e *Engine) PostManualJournal(ctx context.Context, tx *gorm.DB, in ManualJournal) (*Result, error) {
	run := func(t *gorm.DB) (*Result, error) {
		if in.JournalDate.IsZero() {
			return nil, errors.New("accounting_engine: JournalDate wajib diisi")
		}
		if strings.TrimSpace(in.Description) == "" {
			return nil, errors.New("accounting_engine: keterangan jurnal wajib diisi")
		}
		jt := in.JournalType
		if jt == "" {
			jt = "MANUAL"
		}
		lines := make([]journalLineModel, 0, len(in.Lines))
		rs := newResolver(t)
		for _, l := range in.Lines {
			debit, credit := l.Debit.Round(2), l.Credit.Round(2)
			if debit.IsNegative() || credit.IsNegative() {
				return nil, ErrNegativeAmount
			}
			if debit.IsZero() == credit.IsZero() {
				return nil, errors.New("accounting_engine: setiap baris harus berisi debit ATAU kredit")
			}
			acc, err := rs.account(l.AccountID)
			if err != nil {
				return nil, err
			}
			cc := l.CostCenterID
			if cc == nil && acc.RequiresCostCenter {
				def, err := rs.defaultCostCenter()
				if err != nil {
					return nil, err
				}
				cc = &def
			}
			lines = append(lines, journalLineModel{AccountID: l.AccountID, CostCenterID: cc, Debit: debit, Credit: credit, Description: l.Description})
		}
		if err := validateBalanced(lines); err != nil {
			return nil, err
		}
		periodID, err := openPeriod(t, in.JournalDate)
		if err != nil {
			return nil, err
		}
		j := journalModel{
			JournalDate: dateOnly(in.JournalDate),
			PeriodID:    periodID,
			JournalType: jt,
			Description: in.Description,
			Status:      "DRAFT",
			CreatedBy:   in.UserID,
		}
		if in.SourceModule != "" {
			m := in.SourceModule
			j.SourceModule = &m
		}
		if in.SourceRefType != "" {
			s := in.SourceRefType
			j.SourceRefType = &s
		}
		if in.SourceRefID != 0 {
			id := in.SourceRefID
			j.SourceRefID = &id
		}
		return e.persist(t, &j, lines, in.AutoPost, in.UserID)
	}

	if tx != nil {
		return run(tx.WithContext(ctx))
	}
	var res *Result
	err := e.db.WithContext(ctx).Transaction(func(inner *gorm.DB) error {
		r, err := run(inner)
		res = r
		return err
	})
	return res, err
}

// ReverseJournal membuat jurnal pembalik (debit<->kredit) atas jurnal POSTED lalu menandai aslinya REVERSED.
func (e *Engine) ReverseJournal(ctx context.Context, tx *gorm.DB, journalID int64, reverseDate time.Time, reason string, userID *int64) (*Result, error) {
	run := func(t *gorm.DB) (*Result, error) {
		var orig journalModel
		if err := t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&orig, journalID).Error; err != nil {
			return nil, err
		}
		if orig.Status != "POSTED" {
			return nil, ErrNotPosted
		}
		var origLines []journalLineModel
		if err := t.Where("journal_id = ?", orig.ID).Order("line_no").Find(&origLines).Error; err != nil {
			return nil, err
		}
		rev := make([]journalLineModel, 0, len(origLines))
		for _, l := range origLines {
			rev = append(rev, journalLineModel{
				AccountID: l.AccountID, CostCenterID: l.CostCenterID,
				Debit: l.Credit, Credit: l.Debit, Description: "Pembalikan: " + l.Description,
			})
		}
		periodID, err := openPeriod(t, reverseDate)
		if err != nil {
			return nil, err
		}
		desc := fmt.Sprintf("Pembalikan jurnal %s", orig.JournalNo)
		if strings.TrimSpace(reason) != "" {
			desc += " - " + reason
		}
		origID := orig.ID
		j := journalModel{
			JournalDate:   dateOnly(reverseDate),
			PeriodID:      periodID,
			JournalType:   "PEMBALIK",
			SourceModule:  orig.SourceModule,
			RuleCode:      orig.RuleCode,
			SourceRefType: orig.SourceRefType,
			SourceRefID:   orig.SourceRefID,
			Description:   desc,
			Status:        "DRAFT",
			ReversalOfID:  &origID,
			CreatedBy:     userID,
		}
		res, err := e.persist(t, &j, rev, true, userID)
		if err != nil {
			return nil, err
		}
		if err := t.Model(&journalModel{}).Where("id = ?", orig.ID).Update("status", "REVERSED").Error; err != nil {
			return nil, err
		}
		return res, nil
	}
	if tx != nil {
		return run(tx.WithContext(ctx))
	}
	var res *Result
	err := e.db.WithContext(ctx).Transaction(func(inner *gorm.DB) error {
		r, err := run(inner)
		res = r
		return err
	})
	return res, err
}

// validateBalanced memastikan total debit == total kredit (decimal, 2 digit) dan jurnal tidak kosong.
func validateBalanced(lines []journalLineModel) error {
	if len(lines) < 2 {
		return ErrEmptyJournal
	}
	debit, credit := decimal.Zero, decimal.Zero
	for _, l := range lines {
		debit = debit.Add(l.Debit)
		credit = credit.Add(l.Credit)
	}
	if !debit.Equal(credit) {
		return fmt.Errorf("%w (debit %s, kredit %s, selisih %s)", ErrUnbalanced, debit.StringFixed(2), credit.StringFixed(2), debit.Sub(credit).StringFixed(2))
	}
	return nil
}

// ValidateAmounts adalah helper publik untuk modul lain yang ingin memvalidasi pasangan debit/kredit
// sebelum memanggil engine.
func ValidateAmounts(debits, credits []decimal.Decimal) error {
	d, c := decimal.Zero, decimal.Zero
	for _, v := range debits {
		d = d.Add(v)
	}
	for _, v := range credits {
		c = c.Add(v)
	}
	if d.IsZero() && c.IsZero() {
		return ErrEmptyJournal
	}
	if !d.Equal(c) {
		return fmt.Errorf("%w (debit %s, kredit %s)", ErrUnbalanced, d.StringFixed(2), c.StringFixed(2))
	}
	return nil
}

func (e *Engine) persist(tx *gorm.DB, j *journalModel, lines []journalLineModel, autoPost bool, userID *int64) (*Result, error) {
	var no string
	period := j.JournalDate.Format("200601")
	if err := tx.Raw("SELECT next_doc_number('JRN', ?, ?, 6)", period, "JRN-"+period+"-").Scan(&no).Error; err != nil {
		return nil, err
	}
	j.JournalNo = no
	if err := tx.Create(j).Error; err != nil {
		return nil, err
	}
	for i := range lines {
		lines[i].ID = 0
		lines[i].JournalID = j.ID
		lines[i].LineNo = int16(i + 1)
	}
	if err := tx.CreateInBatches(&lines, 200).Error; err != nil {
		return nil, err
	}

	status := "DRAFT"
	if autoPost {
		now := time.Now()
		upd := map[string]any{"status": "POSTED", "posted_at": now}
		if userID != nil {
			upd["posted_by"] = *userID
		}
		// Trigger database memvalidasi ulang keseimbangan, status periode, dan memperbarui account_balances.
		if err := tx.Model(&journalModel{}).Where("id = ? AND status = 'DRAFT'", j.ID).Updates(upd).Error; err != nil {
			return nil, err
		}
		status = "POSTED"
	}

	var fresh journalModel
	if err := tx.First(&fresh, j.ID).Error; err != nil {
		return nil, err
	}
	return &Result{JournalID: fresh.ID, JournalNo: fresh.JournalNo, Status: status, TotalDebit: fresh.TotalDebit, TotalCredit: fresh.TotalCredit}, nil
}

func openPeriod(tx *gorm.DB, date time.Time) (int64, error) {
	var p fiscalPeriodModel
	err := tx.Clauses(clause.Locking{Strength: "SHARE"}).
		Where("? BETWEEN start_date AND end_date", date.Format("2006-01-02")).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, fmt.Errorf("%w (%s)", ErrPeriodNotFound, date.Format("2006-01-02"))
	}
	if err != nil {
		return 0, err
	}
	if p.Status != "OPEN" {
		return 0, fmt.Errorf("%w (%s)", ErrPeriodClosed, date.Format("2006-01-02"))
	}
	return p.ID, nil
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func dropZero(lines []journalLineModel) []journalLineModel {
	out := lines[:0]
	for _, l := range lines {
		if l.Debit.IsZero() && l.Credit.IsZero() {
			continue
		}
		out = append(out, l)
	}
	return out
}

// ----------------------------------------------------------------------------------------------
// Resolver akun & cost center
// ----------------------------------------------------------------------------------------------

type resolver struct {
	tx          *gorm.DB
	byCode      map[string]accountModel
	byID        map[int64]accountModel
	defaultCCID int64
}

func newResolver(tx *gorm.DB) *resolver {
	return &resolver{tx: tx, byCode: map[string]accountModel{}, byID: map[int64]accountModel{}}
}

func (r *resolver) account(id int64) (accountModel, error) {
	if a, ok := r.byID[id]; ok {
		return a, nil
	}
	var a accountModel
	if err := r.tx.First(&a, id).Error; err != nil {
		return a, fmt.Errorf("akun COA %d tidak ditemukan: %w", id, err)
	}
	if !a.IsPostable {
		return a, fmt.Errorf("akun %s adalah akun header dan tidak dapat dijurnal", a.Code)
	}
	r.byID[id] = a
	r.byCode[a.Code] = a
	return a, nil
}

func (r *resolver) accountByCode(code string) (accountModel, error) {
	if a, ok := r.byCode[code]; ok {
		return a, nil
	}
	var a accountModel
	if err := r.tx.Where("code = ? AND deleted_at IS NULL", code).First(&a).Error; err != nil {
		return a, fmt.Errorf("akun COA %s tidak ditemukan: %w", code, err)
	}
	if !a.IsPostable {
		return a, fmt.Errorf("akun %s adalah akun header dan tidak dapat dijurnal", a.Code)
	}
	r.byCode[code] = a
	r.byID[a.ID] = a
	return a, nil
}

func (r *resolver) defaultCostCenter() (int64, error) {
	if r.defaultCCID != 0 {
		return r.defaultCCID, nil
	}
	var id int64
	if err := r.tx.Raw("SELECT id FROM cost_centers WHERE code = ? AND deleted_at IS NULL", defaultCostCenterCode).Scan(&id).Error; err != nil {
		return 0, err
	}
	if id == 0 {
		return 0, fmt.Errorf("cost center default %s tidak ditemukan", defaultCostCenterCode)
	}
	r.defaultCCID = id
	return id, nil
}

func (r *resolver) costCenter(src string, acc accountModel, ev Event, groupID int64) (*int64, error) {
	var cc *int64
	if src == "PAYLOAD" || src == "UNIT_TRANSAKSI" {
		if groupID != 0 {
			if v, ok := ev.RevenueCostCenters[groupID]; ok && v != 0 {
				cc = &v
			}
		}
		if cc == nil {
			cc = ev.CostCenterID
		}
	}
	if cc == nil && (acc.RequiresCostCenter || src == "PAYLOAD") && acc.RequiresCostCenter {
		def, err := r.defaultCostCenter()
		if err != nil {
			return nil, err
		}
		cc = &def
	}
	if cc != nil && !acc.RequiresCostCenter && src == "NONE" {
		return nil, nil
	}
	return cc, nil
}

func (r *resolver) buildLines(rl ruleLineModel, ev Event) ([]journalLineModel, error) {
	desc := ""
	if rl.Description != nil {
		desc = *rl.Description
	}

	// Resolver yang memecah satu baris aturan menjadi banyak baris.
	if rl.AccountResolver != nil && *rl.AccountResolver == "REVENUE_BY_TARIFF_GROUP" {
		return r.revenueLines(rl, ev, desc)
	}

	amount := ev.Amounts[rl.AmountKey].Round(2)
	if amount.IsZero() {
		return nil, nil
	}

	var acc accountModel
	var err error
	switch {
	case rl.AccountID != nil:
		acc, err = r.account(*rl.AccountID)
	case rl.AccountResolver != nil:
		acc, err = r.resolveAccount(*rl.AccountResolver, ev)
	default:
		err = ErrUnknownResolver
	}
	if err != nil {
		return nil, err
	}
	cc, err := r.costCenter(rl.CostCenterSource, acc, ev, 0)
	if err != nil {
		return nil, err
	}
	return []journalLineModel{makeLine(rl.Side, acc.ID, cc, amount, desc)}, nil
}

func (r *resolver) revenueLines(rl ruleLineModel, ev Event, desc string) ([]journalLineModel, error) {
	if len(ev.RevenueByGroup) == 0 {
		total := ev.Amounts[rl.AmountKey].Round(2)
		if total.IsZero() {
			return nil, nil
		}
		acc, err := r.accountByCode(fallbackRevenueCode)
		if err != nil {
			return nil, err
		}
		cc, err := r.costCenter(rl.CostCenterSource, acc, ev, 0)
		if err != nil {
			return nil, err
		}
		return []journalLineModel{makeLine(rl.Side, acc.ID, cc, total, desc)}, nil
	}

	groupIDs := make([]int64, 0, len(ev.RevenueByGroup))
	for id := range ev.RevenueByGroup {
		groupIDs = append(groupIDs, id)
	}
	sort.Slice(groupIDs, func(i, j int) bool { return groupIDs[i] < groupIDs[j] })

	type groupRow struct {
		ID           int64
		RevenueCOAID *int64 `gorm:"column:revenue_coa_id"`
	}
	var rows []groupRow
	if err := r.tx.Table("tariff_groups").Select("id, revenue_coa_id").Where("id IN ?", groupIDs).Scan(&rows).Error; err != nil {
		return nil, err
	}
	coaByGroup := make(map[int64]int64, len(rows))
	for _, row := range rows {
		if row.RevenueCOAID != nil {
			coaByGroup[row.ID] = *row.RevenueCOAID
		}
	}

	var out []journalLineModel
	for _, gid := range groupIDs {
		amount := ev.RevenueByGroup[gid].Round(2)
		if amount.IsZero() {
			continue
		}
		coaID, ok := coaByGroup[gid]
		if !ok {
			return nil, fmt.Errorf("kelompok tarif %d belum dipetakan ke akun pendapatan", gid)
		}
		acc, err := r.account(coaID)
		if err != nil {
			return nil, err
		}
		cc, err := r.costCenter(rl.CostCenterSource, acc, ev, gid)
		if err != nil {
			return nil, err
		}
		out = append(out, makeLine(rl.Side, acc.ID, cc, amount, desc))
	}
	return out, nil
}

func (r *resolver) resolveAccount(name string, ev Event) (accountModel, error) {
	switch name {
	case "BANK_ACCOUNT":
		if ev.BankAccountID == nil {
			return accountModel{}, fmt.Errorf("%w: BankAccountID", ErrMissingContext)
		}
		var coaID int64
		if err := r.tx.Raw("SELECT coa_id FROM bank_accounts WHERE id = ? AND deleted_at IS NULL", *ev.BankAccountID).Scan(&coaID).Error; err != nil {
			return accountModel{}, err
		}
		if coaID == 0 {
			return accountModel{}, fmt.Errorf("rekening kas/bank %d tidak ditemukan", *ev.BankAccountID)
		}
		return r.account(coaID)

	case "CASH_BY_PAYMENT_METHOD":
		if strings.EqualFold(ev.PaymentMethod, "TUNAI") {
			switch strings.ToUpper(ev.CashModule) {
			case "KANTIN":
				return r.accountByCode("1.1.01.04")
			case "PARKIR":
				return r.accountByCode("1.1.01.05")
			default:
				return r.accountByCode("1.1.01.03")
			}
		}
		if ev.PaymentMethod == "" {
			return accountModel{}, fmt.Errorf("%w: PaymentMethod", ErrMissingContext)
		}
		return r.accountByCode("1.1.01.20")

	case "AR_BY_INVOICE_TYPE":
		code := map[string]string{
			"PASIEN": "1.1.02.01", "BPJS": "1.1.02.02", "ASURANSI": "1.1.02.03", "KORPORAT": "1.1.02.03",
			"TENANT": "1.1.02.04", "CSR": "1.1.02.06",
		}[strings.ToUpper(ev.InvoiceType)]
		if code == "" {
			return accountModel{}, fmt.Errorf("%w: InvoiceType=%q", ErrMissingContext, ev.InvoiceType)
		}
		return r.accountByCode(code)

	case "AP_BY_VENDOR_TYPE":
		switch strings.ToUpper(ev.VendorType) {
		case "PBF":
			return r.accountByCode("2.1.01.01")
		case "KONSINYASI":
			return r.accountByCode("2.1.01.03")
		default:
			return r.accountByCode("2.1.01.02")
		}

	case "ASSET_BY_CATEGORY", "ACCUM_DEPRECIATION_BY_CATEGORY", "DEPRECIATION_EXPENSE":
		if ev.AssetCategoryID == nil {
			return accountModel{}, fmt.Errorf("%w: AssetCategoryID", ErrMissingContext)
		}
		col := map[string]string{
			"ASSET_BY_CATEGORY":              "asset_coa_id",
			"ACCUM_DEPRECIATION_BY_CATEGORY": "accumulated_coa_id",
			"DEPRECIATION_EXPENSE":           "expense_coa_id",
		}[name]
		var coaID int64
		if err := r.tx.Raw("SELECT "+col+" FROM asset_categories WHERE id = ?", *ev.AssetCategoryID).Scan(&coaID).Error; err != nil {
			return accountModel{}, err
		}
		if coaID == 0 {
			return accountModel{}, fmt.Errorf("kategori aset %d belum memiliki akun %s", *ev.AssetCategoryID, col)
		}
		return r.account(coaID)

	case "TAX_ACCOUNT":
		code := map[string]string{
			"PPN": "2.1.03.01", "PPH21": "2.1.03.02", "PPH22": "2.1.03.03", "PPH23": "2.1.03.03",
			"PPH4_2": "2.1.03.04", "PPH25": "2.1.03.05", "PPH29": "2.1.03.05",
		}[strings.ToUpper(ev.TaxType)]
		if code == "" {
			return accountModel{}, fmt.Errorf("%w: TaxType=%q", ErrMissingContext, ev.TaxType)
		}
		return r.accountByCode(code)
	}
	return accountModel{}, fmt.Errorf("%w: %s", ErrUnknownResolver, name)
}

func makeLine(side string, accountID int64, cc *int64, amount decimal.Decimal, desc string) journalLineModel {
	l := journalLineModel{AccountID: accountID, CostCenterID: cc, Description: desc, Debit: decimal.Zero, Credit: decimal.Zero}
	if side == "D" {
		l.Debit = amount
	} else {
		l.Credit = amount
	}
	return l
}

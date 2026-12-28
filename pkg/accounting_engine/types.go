// Package accounting_engine adalah Auto-Journal Engine bersama untuk seluruh modul keuangan
// (kasir, farmasi, gudang, kantin, parkir/tenant, aset, payroll). Aturan jurnal dibaca dari tabel
// auto_journal_rules / auto_journal_rule_lines; engine memastikan debit = kredit memakai shopspring/decimal.
package accounting_engine

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

// Error yang dapat dikenali pemanggil.
var (
	ErrRuleNotFound    = errors.New("aturan auto-jurnal tidak ditemukan atau nonaktif")
	ErrPeriodNotFound  = errors.New("periode fiskal untuk tanggal jurnal tidak ditemukan")
	ErrPeriodClosed    = errors.New("periode fiskal sudah ditutup")
	ErrUnbalanced      = errors.New("jurnal tidak seimbang: total debit tidak sama dengan total kredit")
	ErrEmptyJournal    = errors.New("jurnal tidak memiliki baris bernilai")
	ErrNegativeAmount  = errors.New("nilai jurnal tidak boleh negatif")
	ErrUnknownResolver = errors.New("account resolver tidak dikenal")
	ErrMissingContext  = errors.New("data konteks resolver akun tidak lengkap")
	ErrNotPosted       = errors.New("jurnal belum berstatus POSTED")
)

// Event menggambarkan satu kejadian bisnis yang harus dijurnal.
type Event struct {
	RuleCode      string                     // kode aturan, mis. KASIR_PAYMENT_TUNAI
	JournalDate   time.Time                  // tanggal transaksi (menentukan periode fiskal)
	SourceModule  string                     // KASIR, FARMASI, ...
	SourceRefType string                     // nama tabel sumber, mis. payments
	SourceRefID   int64                      // id dokumen sumber (idempotensi); 0 = tanpa idempotensi
	Description   string                     // keterangan jurnal
	Amounts       map[string]decimal.Decimal // nilai per amount_key aturan (total, tax, cogs, ...)
	UserID        *int64                     // user pemroses

	// Konteks resolver akun / cost center.
	CostCenterID       *int64                    // cost center transaksi (poli/bangsal/unit)
	BankAccountID      *int64                    // untuk resolver BANK_ACCOUNT
	PaymentMethod      string                    // TUNAI, EDC, QRIS, VA, TRANSFER (CASH_BY_PAYMENT_METHOD)
	CashModule         string                    // KASIR, KANTIN, PARKIR (kas fisik pada pembayaran tunai)
	InvoiceType        string                    // PASIEN, BPJS, ASURANSI, TENANT, CSR (AR_BY_INVOICE_TYPE)
	VendorType         string                    // PBF, KONSINYASI, UMUM (AP_BY_VENDOR_TYPE)
	AssetCategoryID    *int64                    // kategori aset (resolver aset/penyusutan)
	TaxType            string                    // PPH21, PPH23, PPH4_2, PPH25, PPN (TAX_ACCOUNT)
	RevenueByGroup     map[int64]decimal.Decimal // tariff_group_id -> pendapatan (REVENUE_BY_TARIFF_GROUP)
	RevenueCostCenters map[int64]int64           // tariff_group_id -> cost_center_id (opsional, menimpa CostCenterID)
}

// ManualLine adalah baris jurnal manual / penyesuaian.
type ManualLine struct {
	AccountID    int64
	CostCenterID *int64
	Debit        decimal.Decimal
	Credit       decimal.Decimal
	Description  string
}

// ManualJournal adalah input jurnal manual.
type ManualJournal struct {
	JournalDate   time.Time
	JournalType   string // MANUAL, PENYESUAIAN, PENUTUP, PEMBALIK, SALDO_AWAL
	SourceModule  string
	SourceRefType string
	SourceRefID   int64
	Description   string
	Lines         []ManualLine
	UserID        *int64
	AutoPost      bool
}

// Result adalah jurnal hasil posting.
type Result struct {
	JournalID   int64
	JournalNo   string
	Status      string
	TotalDebit  decimal.Decimal
	TotalCredit decimal.Decimal
	Duplicate   bool // true bila jurnal sudah pernah dibuat (idempotensi) dan dikembalikan apa adanya
}

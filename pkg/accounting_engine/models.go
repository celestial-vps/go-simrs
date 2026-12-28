package accounting_engine

import (
	"time"

	"github.com/shopspring/decimal"
)

// Model internal engine (memetakan tabel migrasi 000014). Sengaja terpisah dari modul bisnis
// agar pkg tidak bergantung pada internal/.

type journalModel struct {
	ID            int64           `gorm:"primaryKey"`
	JournalNo     string          `gorm:"column:journal_no"`
	JournalDate   time.Time       `gorm:"column:journal_date;type:date"`
	PeriodID      int64           `gorm:"column:period_id"`
	JournalType   string          `gorm:"column:journal_type"`
	SourceModule  *string         `gorm:"column:source_module"`
	RuleCode      *string         `gorm:"column:rule_code"`
	SourceRefType *string         `gorm:"column:source_ref_type"`
	SourceRefID   *int64          `gorm:"column:source_ref_id"`
	Description   string          `gorm:"column:description"`
	TotalDebit    decimal.Decimal `gorm:"column:total_debit"`
	TotalCredit   decimal.Decimal `gorm:"column:total_credit"`
	Status        string          `gorm:"column:status"`
	ReversalOfID  *int64          `gorm:"column:reversal_of_id"`
	PostedBy      *int64          `gorm:"column:posted_by"`
	PostedAt      *time.Time      `gorm:"column:posted_at"`
	CreatedBy     *int64          `gorm:"column:created_by"`
	CreatedAt     time.Time       `gorm:"column:created_at"`
	UpdatedAt     time.Time       `gorm:"column:updated_at"`
}

func (journalModel) TableName() string { return "journals" }

type journalLineModel struct {
	ID           int64           `gorm:"primaryKey"`
	JournalID    int64           `gorm:"column:journal_id"`
	LineNo       int16           `gorm:"column:line_no"`
	AccountID    int64           `gorm:"column:account_id"`
	CostCenterID *int64          `gorm:"column:cost_center_id"`
	Debit        decimal.Decimal `gorm:"column:debit"`
	Credit       decimal.Decimal `gorm:"column:credit"`
	Description  string          `gorm:"column:description"`
}

func (journalLineModel) TableName() string { return "journal_lines" }

type fiscalPeriodModel struct {
	ID     int64  `gorm:"primaryKey"`
	Status string `gorm:"column:status"`
}

func (fiscalPeriodModel) TableName() string { return "fiscal_periods" }

type ruleModel struct {
	ID       int64  `gorm:"primaryKey"`
	RuleCode string `gorm:"column:rule_code"`
	AutoPost bool   `gorm:"column:auto_post"`
	IsActive bool   `gorm:"column:is_active"`
}

func (ruleModel) TableName() string { return "auto_journal_rules" }

type ruleLineModel struct {
	ID               int64   `gorm:"primaryKey"`
	RuleID           int64   `gorm:"column:rule_id"`
	LineOrder        int16   `gorm:"column:line_order"`
	Side             string  `gorm:"column:side"`
	AccountID        *int64  `gorm:"column:account_id"`
	AccountResolver  *string `gorm:"column:account_resolver"`
	AmountKey        string  `gorm:"column:amount_key"`
	CostCenterSource string  `gorm:"column:cost_center_source"`
	Description      *string `gorm:"column:description"`
}

func (ruleLineModel) TableName() string { return "auto_journal_rule_lines" }

type accountModel struct {
	ID                 int64  `gorm:"primaryKey"`
	Code               string `gorm:"column:code"`
	IsPostable         bool   `gorm:"column:is_postable"`
	RequiresCostCenter bool   `gorm:"column:requires_cost_center"`
}

func (accountModel) TableName() string { return "coa_accounts" }

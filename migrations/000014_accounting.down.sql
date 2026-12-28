DROP VIEW IF EXISTS v_budget_vs_actual;
DROP VIEW IF EXISTS v_ap_aging;
DROP VIEW IF EXISTS v_ar_aging;
DROP VIEW IF EXISTS v_income_statement;
DROP VIEW IF EXISTS v_trial_balance;

-- kembalikan fungsi trigger pembayaran invoice ke versi 000010 (tanpa ar_receipts)
DROP TRIGGER IF EXISTS trg_ar_receipt_apply_invoice ON ar_receipts;
DROP TRIGGER IF EXISTS trg_ap_alloc_apply_invoice ON ap_payment_allocations;
DROP FUNCTION IF EXISTS trg_ap_alloc_apply_invoice();
DROP FUNCTION IF EXISTS trg_ar_receipt_apply_invoice();
CREATE OR REPLACE FUNCTION trg_payment_apply_invoice() RETURNS trigger AS $$
DECLARE
    v_paid NUMERIC(18,2);
    v_total NUMERIC(18,2);
BEGIN
    SELECT COALESCE(SUM(total_paid),0) INTO v_paid FROM payments WHERE invoice_id = NEW.invoice_id AND status = 'SUKSES';
    SELECT total_amount INTO v_total FROM invoices WHERE id = NEW.invoice_id FOR UPDATE;
    UPDATE invoices
       SET paid_amount = LEAST(v_paid, v_total),
           status = CASE WHEN v_paid >= v_total THEN 'LUNAS' WHEN v_paid > 0 THEN 'SEBAGIAN' ELSE status END,
           updated_at = now()
     WHERE id = NEW.invoice_id AND status NOT IN ('BATAL','HAPUS_BUKU');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
DROP FUNCTION IF EXISTS fn_refresh_invoice_paid(BIGINT);

DO $$
DECLARE
    t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'drug_goods_receipts','drug_returns','drug_destructions','stock_opnames','production_orders',
        'invoices','deposits','payments','refunds','csr_fund_transactions','csr_allocations',
        'canteen_sales','parking_daily_deposits','goods_receipts','vendor_invoices'
    ] LOOP
        EXECUTE format('ALTER TABLE %I DROP CONSTRAINT IF EXISTS %I', t, 'fk_' || t || '_journal');
    END LOOP;
END $$;

ALTER TABLE asset_categories DROP CONSTRAINT IF EXISTS fk_asset_cat_exp_coa;
ALTER TABLE asset_categories DROP CONSTRAINT IF EXISTS fk_asset_cat_accum_coa;
ALTER TABLE asset_categories DROP CONSTRAINT IF EXISTS fk_asset_cat_asset_coa;
ALTER TABLE purchase_requests DROP CONSTRAINT IF EXISTS fk_pr_budget_line;
ALTER TABLE billing_items DROP CONSTRAINT IF EXISTS fk_billing_items_cc;
ALTER TABLE tariff_groups DROP CONSTRAINT IF EXISTS fk_tariff_groups_coa;
ALTER TABLE payment_lines DROP CONSTRAINT IF EXISTS fk_payment_lines_settlement;

DROP TABLE IF EXISTS tax_transactions CASCADE;
DROP TABLE IF EXISTS unit_cost_calculations CASCADE;
DROP TABLE IF EXISTS cost_allocation_rules CASCADE;
DROP TABLE IF EXISTS budget_lines CASCADE;
DROP TABLE IF EXISTS budgets CASCADE;
DROP TABLE IF EXISTS depreciation_lines CASCADE;
DROP TABLE IF EXISTS depreciation_runs CASCADE;
DROP TABLE IF EXISTS ap_payment_allocations CASCADE;
DROP TABLE IF EXISTS ap_payments CASCADE;
DROP TABLE IF EXISTS ar_receipts CASCADE;
DROP TABLE IF EXISTS settlement_batches CASCADE;
DROP TABLE IF EXISTS bank_statement_lines CASCADE;
DROP TABLE IF EXISTS bank_statements CASCADE;
DROP TABLE IF EXISTS bank_transactions CASCADE;
DROP TABLE IF EXISTS bank_accounts CASCADE;
DROP TABLE IF EXISTS auto_journal_rule_lines CASCADE;
DROP TABLE IF EXISTS auto_journal_rules CASCADE;
DROP TABLE IF EXISTS journal_lines CASCADE;
DROP FUNCTION IF EXISTS trg_journal_line_lock() CASCADE;
DROP TABLE IF EXISTS account_balances CASCADE;
DROP TABLE IF EXISTS journals CASCADE;
DROP FUNCTION IF EXISTS trg_journal_after_post() CASCADE;
DROP FUNCTION IF EXISTS trg_journal_before_update() CASCADE;
DROP TABLE IF EXISTS fiscal_periods CASCADE;
DROP TABLE IF EXISTS cost_centers CASCADE;
DROP TABLE IF EXISTS coa_accounts CASCADE;

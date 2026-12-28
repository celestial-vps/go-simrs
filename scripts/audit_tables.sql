-- Audit: memastikan seluruh tabel yang dibutuhkan ada dan kolom uang memakai NUMERIC(18,2).
WITH required(name) AS (VALUES
 ('users'),('roles'),('permissions'),('role_permissions'),('audit_logs'),
 ('departments'),('polyclinics'),('rooms'),('beds'),('icd10_codes'),('icd9cm_codes'),
 ('tariff_items'),('tariff_prices'),
 ('patients'),('patient_insurances'),('registrations'),('queue_tickets'),('bed_assignments'),('assessments'),('cppt_entries'),
 ('diagnoses'),('medical_procedures'),('lab_orders'),('lab_results'),('rad_orders'),('rad_reports'),('or_schedules'),('operation_reports'),
 ('drug_items'),('warehouses'),('pharmacy_depots'),('stock_batches'),('purchase_orders'),('purchase_order_items'),('drug_purchase_orders'),
 ('prescriptions'),('prescription_items'),('compounding_recipes'),('compounding_recipe_items'),('prescription_compounds'),('compound_ingredients'),
 ('invoices'),('billing_items'),('billing_item_allocations'),('payments'),('deposits'),('csr_funds'),('csr_allocations'),('bpjs_sep'),
 ('bpjs_mjkn_task_logs'),('claims'),('payers'),('guarantee_letters'),('integration_logs'),
 ('coa_accounts'),('cost_centers'),('journals'),('journal_lines'),('vendor_invoices'),('fixed_assets'),('depreciation_lines'),('budgets'),
 ('employees'),('employee_credentials'),('shift_patterns'),('employee_shifts'),('attendances'),('shift_swap_requests'),('doctor_salary_configs'),
 ('doctor_fee_rules'),('doctor_fee_transactions'),('remun_indices'),('employee_remun_indices'),('payroll_periods'),('payroll_slips'),('payroll_slip_items'),
 ('canteen_products'),('canteen_sales'),('canteen_sale_items'),('staff_meal_claims'),('parking_daily_deposits'),('tenants'),('tenant_contracts'),
 ('tenant_meter_readings'),('tenant_invoices')
)
SELECT 'MISSING: ' || r.name AS result
FROM required r
LEFT JOIN information_schema.tables t ON t.table_schema = 'public' AND t.table_name = r.name
WHERE t.table_name IS NULL
UNION ALL
SELECT 'OK: ' || count(*) || ' tabel wajib ditemukan' FROM required r
JOIN information_schema.tables t ON t.table_schema = 'public' AND t.table_name = r.name;

-- Kolom uang yang bukan NUMERIC(18,2) (nama kolom mengandung amount/price/fee/cost/salary/total/debit/credit/jasa/bhp/sewa)
SELECT 'NON_18_2: ' || table_name || '.' || column_name || ' ' || data_type || coalesce('(' || numeric_precision || ',' || numeric_scale || ')','') AS result
FROM information_schema.columns
WHERE table_schema = 'public'
  AND column_name ~ '(amount|price|_fee$|fee_|cost|salary|total|^debit$|^credit$|jasa_|^bhp$|sewa_|tariff$|_rent$|balance|plafond|guarantee$|allowance|_pay$)'
  AND column_name !~ '(pct|count|_qty|qty_|points|kcal|_days|_id$|ratio|rate)'
  AND table_name NOT IN ('v_trial_balance','v_income_statement','v_ar_aging','v_ap_aging','v_budget_vs_actual','v_drug_stock_summary','v_integration_summary','production_orders')
  AND NOT (data_type = 'numeric' AND numeric_precision = 18 AND numeric_scale = 2)
ORDER BY 1;

-- Tipe floating point dilarang
SELECT 'FLOAT: ' || table_name || '.' || column_name AS result
FROM information_schema.columns
WHERE table_schema = 'public' AND data_type IN ('real','double precision','money');

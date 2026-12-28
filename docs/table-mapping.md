# Pemetaan nama tabel (daftar audit -> skema migrasi)

Skema memakai satu sumber data per konsep. Nama di kolom kiri adalah istilah daftar audit; kolom kanan adalah tabel yang benar-benar dipakai model GORM.

| Istilah audit | Tabel di skema | Catatan |
|---|---|---|
| departments | `departments` | Ditambahkan di 000021 (KSM/SMF + departemen non-medis). Struktur organisasi & cost center tetap di `units`. |
| service_tariffs | `tariff_items` + `tariff_prices` | Item tindakan + harga per skema penjamin, kelas kamar, CITO. |
| tariff_components | kolom `jasa_sarana`, `jasa_medis`, `jasa_perawat`, `bhp`, `sewa_alat` pada `tariff_prices` | CHECK memastikan total = jumlah komponen. Disalin ke `billing_items`. |
| bed_mutations | `bed_assignments` (`reason` = MUTASI/NAIK_KELAS/KE_ICU/...) | Riwayat penempatan bed; trigger menyinkronkan status bed. |
| medical_assessments | `assessments` + `assessment_templates` | Form dinamis per poli (JSONB). |
| cppt_notes | `cppt_entries` | |
| diagnosis_records | `diagnoses` | |
| procedure_records | `medical_procedures` | |
| radiology_orders / radiology_results | `rad_orders` / `rad_studies` + `rad_reports` | |
| surgery_schedules / surgery_reports | `or_schedules` / `operation_reports` | |
| drug_master | `drug_items` | |
| warehouses | `pharmacy_depots` (farmasi) dan `warehouses` (gudang umum) | |
| drug_batches | `stock_batches` (+ ledger `stock_movements`) | |
| purchase_orders / purchase_order_items | `drug_purchase_orders`/`_items` (farmasi) dan `purchase_orders`/`_items` (umum) | |
| compounding_recipes / compounding_ingredients | `compounding_recipes` + `compounding_recipe_items` (master, 000021); `prescription_compounds` + `compound_ingredients` (per resep) | |
| invoice_items | `billing_items` + `billing_item_allocations` | Alokasi baris tagihan ke invoice per penjamin (split billing). |
| patient_deposits | `deposits` | |
| csr_subsidies | `csr_allocations` (+ `csr_beneficiaries`) | |
| bpjs_seps | `bpjs_sep` | |
| bpjs_queue_tasks | `bpjs_mjkn_task_logs` | Task ID 1-7. |
| eklaim_submissions | `claims` + `claim_status_histories` + `integration_logs` (system_code BPJS_EKLAIM) | |
| insurance_providers | `payers` (+ `insurance_contracts`) | |
| insurance_guarantee_letters | `guarantee_letters` | |
| chart_of_accounts | `coa_accounts` | |
| journal_entries | `journals` | |
| accounts_receivable | `invoices` + view `v_ar_aging` | |
| accounts_payable | `vendor_invoices` + view `v_ap_aging` | |
| asset_depreciations | `depreciation_runs` + `depreciation_lines` | |
| medical_credentials | `employee_credentials` (+ `clinical_privileges`) | |
| shift_schedules | `shift_patterns` + `employee_shifts` | |
| medical_fee_distributions | `doctor_fee_rules` + `doctor_fee_transactions` | |
| remuneration_points | `remun_indices` + `employee_remun_indices` + `remun_kpi_scores` + `remun_results` | |
| payrolls / payroll_items | `payroll_periods` + `payroll_slips` / `payroll_slip_items` | |
| canteen_menu_items | `canteen_products` (+ `canteen_recipe_items`) | |
| canteen_orders / canteen_order_items | `canteen_sales` / `canteen_sale_items` | |
| staff_meal_vouchers | `staff_meal_rules` + `staff_meal_claims` | |
| parking_daily_reconciliations | `parking_daily_deposits` | |
| commercial_tenants | `tenants` | |
| tenant_utility_bills | `tenant_meters` + `tenant_meter_readings` + `tenant_invoices` | |

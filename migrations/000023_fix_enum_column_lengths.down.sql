-- Mengembalikan panjang kolom semula. Gagal bila sudah ada data yang lebih panjang dari batas lama.

DROP VIEW IF EXISTS v_integration_summary;

ALTER TABLE admissions ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE ambulance_trips ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE ambulances ALTER COLUMN ambulance_type TYPE VARCHAR(12);
ALTER TABLE asset_categories ALTER COLUMN depreciation_method TYPE VARCHAR(15);
ALTER TABLE bank_statements ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE canteen_sales ALTER COLUMN customer_type TYPE VARCHAR(10);
ALTER TABLE canteen_sales ALTER COLUMN payment_method TYPE VARCHAR(10);
ALTER TABLE chemo_protocols ALTER COLUMN emetogenic_risk TYPE VARCHAR(10);
ALTER TABLE claim_disputes ALTER COLUMN dispute_type TYPE VARCHAR(15);
ALTER TABLE claims ALTER COLUMN claim_type TYPE VARCHAR(10);
ALTER TABLE claims ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE control_letters ALTER COLUMN letter_type TYPE VARCHAR(12);
ALTER TABLE control_letters ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE csr_allocations ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE digital_signatures ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE dispensings ALTER COLUMN dispense_type TYPE VARCHAR(12);
ALTER TABLE drug_destructions ALTER COLUMN reason TYPE VARCHAR(20);
ALTER TABLE drug_interactions ALTER COLUMN severity TYPE VARCHAR(10);
ALTER TABLE drug_items ALTER COLUMN drug_class TYPE VARCHAR(12);
ALTER TABLE drug_items ALTER COLUMN storage_condition TYPE VARCHAR(15);
ALTER TABLE drug_purchase_orders ALTER COLUMN status TYPE VARCHAR(15);
ALTER TABLE drug_returns ALTER COLUMN return_type TYPE VARCHAR(15);
ALTER TABLE employee_credentials ALTER COLUMN status TYPE VARCHAR(15);
ALTER TABLE fixed_assets ALTER COLUMN condition TYPE VARCHAR(12);
ALTER TABLE integration_logs ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE journals ALTER COLUMN journal_type TYPE VARCHAR(10);
ALTER TABLE lab_orders ALTER COLUMN status TYPE VARCHAR(15);
ALTER TABLE lab_tests ALTER COLUMN discipline TYPE VARCHAR(15);
ALTER TABLE maintenance_work_orders ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE meal_services ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE mortuary_records ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE office_letters ALTER COLUMN classification TYPE VARCHAR(10);
ALTER TABLE office_letters ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE patient_allergies ALTER COLUMN severity TYPE VARCHAR(10);
ALTER TABLE patient_duplicate_candidates ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE patient_safety_incidents ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE payment_lines ALTER COLUMN settlement_status TYPE VARCHAR(10);
ALTER TABLE purchase_requests ALTER COLUMN status TYPE VARCHAR(15);
ALTER TABLE rca_investigations ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE registrations ALTER COLUMN status TYPE VARCHAR(15);
ALTER TABLE satusehat_resource_maps ALTER COLUMN sync_status TYPE VARCHAR(10);
ALTER TABLE sop_documents ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE trainee_profiles ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE trainee_profiles ALTER COLUMN trainee_type TYPE VARCHAR(8);
ALTER TABLE udd_schedules ALTER COLUMN status TYPE VARCHAR(12);
ALTER TABLE vial_sharing_pools ALTER COLUMN status TYPE VARCHAR(10);
ALTER TABLE visum_reports ALTER COLUMN visum_type TYPE VARCHAR(12);

-- v_integration_summary (000016) membaca integration_logs.status: dibuat ulang setelah perubahan tipe.
CREATE VIEW v_integration_summary AS
SELECT system_code, status, COUNT(*) AS total, MAX(created_at) AS last_event_at,
       COUNT(*) FILTER (WHERE status IN ('GAGAL','RETRY') AND attempts >= max_attempts) AS exhausted
FROM integration_logs
WHERE created_at >= now() - interval '7 days'
GROUP BY system_code, status;

DELETE FROM drug_interactions WHERE drug_a_id IN (SELECT id FROM drug_items WHERE code LIKE 'OBT-%') OR drug_b_id IN (SELECT id FROM drug_items WHERE code LIKE 'OBT-%');
DELETE FROM drug_items d WHERE d.code LIKE 'OBT-%' AND NOT EXISTS (SELECT 1 FROM prescription_items i WHERE i.drug_id = d.id);
DELETE FROM operating_rooms o WHERE o.code IN ('OK-1','OK-2','OK-3','OK-4','OK-5','OK-CITO') AND NOT EXISTS (SELECT 1 FROM or_schedules s WHERE s.operating_room_id = o.id);
DELETE FROM queue_counters c WHERE (c.code LIKE 'NS-%' OR c.code LIKE 'RP-%') AND NOT EXISTS (SELECT 1 FROM queue_tickets t WHERE t.counter_id = c.id);

UPDATE menus SET is_active = TRUE WHERE code IN ('lr_darah','ri_vk','bp_cathlab','bp_endoskopi','bp_hd','bp_radioterapi','bp_rehab');
UPDATE menus SET permission_code = 'ok.view' WHERE code = 'bedah_penunjang';
UPDATE menus SET permission_code = 'poli.view' WHERE code = 'rawat_jalan';
UPDATE menus SET path = '/non-medis/gizi', title = 'Instalasi Gizi' WHERE code = 'nm_gizi';
UPDATE menus SET path = '/penunjang/lab', title = 'Laboratorium (LIS)' WHERE code = 'lr_lab';
UPDATE menus SET path = '/bedah/ibs', permission_code = 'ok.view' WHERE code = 'bp_ok';
UPDATE menus SET path = '/icu' WHERE code = 'ri_icu';
UPDATE menus SET path = '/rawat-inap', permission_code = 'rawat_inap.view' WHERE code = 'ri_rawat_inap';
UPDATE menus SET path = '/igd' WHERE code = 'igd_triase';
UPDATE menus SET title = 'Konsul & Surat Kontrol', path = '/poliklinik/konsul', permission_code = 'konsul.view', icon = 'messages-square' WHERE code = 'rj_konsul';
UPDATE menus SET title = 'Rekam Medis Elektronik', path = '/poliklinik/rme', permission_code = 'rme.view' WHERE code = 'rj_rme';
UPDATE menus SET title = 'Antrean Poli (Perawat->Dokter)', path = '/poliklinik/antrean', permission_code = 'poli.view', icon = 'list-ordered' WHERE code = 'rj_antrean';

DELETE FROM role_permissions rp USING roles r, permissions p
WHERE rp.role_id = r.id AND rp.permission_id = p.id AND r.code = 'DOKTER'
  AND p.code IN ('gizi.view','gizi.create','radiologi.update','radiologi.approve','lab.update','lab.approve');
DELETE FROM permissions WHERE code = 'rme.verify' OR module IN ('ranap','operasi');

DROP INDEX IF EXISTS uq_ventilator_reg_time;
DROP INDEX IF EXISTS uq_triage_registration;
DROP INDEX IF EXISTS uq_lab_results_item_param;
DROP INDEX IF EXISTS uq_rad_reports_order;
DROP INDEX IF EXISTS uq_operation_reports_schedule;
ALTER TABLE rad_reports DROP COLUMN IF EXISTS signature_hash;
ALTER TABLE operation_reports DROP COLUMN IF EXISTS signature_hash;
ALTER TABLE medical_resumes DROP COLUMN IF EXISTS signature_hash, DROP COLUMN IF EXISTS signed_by;
DROP INDEX IF EXISTS idx_trainee_supervisions_rx;
DROP INDEX IF EXISTS idx_trainee_supervisions_cppt;
ALTER TABLE trainee_supervisions DROP COLUMN IF EXISTS signature_hash, DROP COLUMN IF EXISTS verified_by,
    DROP COLUMN IF EXISTS prescription_id, DROP COLUMN IF EXISTS cppt_entry_id;
ALTER TABLE cppt_entries DROP COLUMN IF EXISTS signature_hash, DROP COLUMN IF EXISTS signed_at,
    DROP COLUMN IF EXISTS signed_by, DROP COLUMN IF EXISTS entry_type;

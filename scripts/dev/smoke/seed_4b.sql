-- Data uji smoke test Fase 4B (hanya untuk database scratch simrs_test). Idempoten: hapus data SMK-* lalu buat ulang.
BEGIN;

-- ------------------------------------------------------------ pegawai & dokter
INSERT INTO employees (employee_no, full_name, front_title, back_title, gender, employee_type, profession, specialization, status) VALUES
 ('SMK-DPJP', 'Budi Santoso', 'dr.', 'Sp.B', 'L', 'TETAP', 'DOKTER_SPESIALIS', 'Bedah Umum', 'AKTIF'),
 ('SMK-PPDS', 'Rina Ppds', 'dr.', NULL, 'P', 'PPDS', 'DOKTER_UMUM', 'PPDS Bedah', 'AKTIF'),
 ('SMK-ANES', 'Andi Anestesi', 'dr.', 'Sp.An', 'L', 'TETAP', 'DOKTER_SPESIALIS', 'Anestesiologi', 'AKTIF'),
 ('SMK-NURSE', 'Sari Perawat', NULL, 'S.Kep', 'P', 'TETAP', 'PERAWAT', NULL, 'AKTIF'),
 ('SMK-ANALIS', 'Dewi Analis', NULL, 'A.Md.AK', 'P', 'TETAP', 'ANALIS_LAB', NULL, 'AKTIF'),
 ('SMK-GIZI', 'Tono Gizi', NULL, 'S.Gz', 'L', 'TETAP', 'AHLI_GIZI', NULL, 'AKTIF')
ON CONFLICT DO NOTHING;

INSERT INTO doctors (employee_id, is_dpjp, is_surgeon, is_anesthesiologist)
SELECT e.id, e.employee_no <> 'SMK-PPDS', e.employee_no = 'SMK-DPJP', e.employee_no = 'SMK-ANES'
FROM employees e
WHERE e.employee_no IN ('SMK-DPJP', 'SMK-PPDS', 'SMK-ANES')
  AND NOT EXISTS (SELECT 1 FROM doctors d WHERE d.employee_id = e.id AND d.deleted_at IS NULL);

-- STR + SIP berlaku (syarat fn_employee_can_practice)
INSERT INTO employee_credentials (employee_id, credential_type, credential_no, issued_date, expiry_date, status)
SELECT e.id, t.t, 'SMK-' || t.t || '-' || e.id, CURRENT_DATE - 365, CURRENT_DATE + 730, 'AKTIF'
FROM employees e CROSS JOIN (VALUES ('STR'), ('SIP')) AS t(t)
WHERE e.employee_no IN ('SMK-DPJP', 'SMK-PPDS', 'SMK-ANES', 'SMK-NURSE')
  AND NOT EXISTS (SELECT 1 FROM employee_credentials c WHERE c.employee_id = e.id AND c.credential_type = t.t AND c.deleted_at IS NULL);

-- ------------------------------------------------------------ user per role (password = password superadmin)
UPDATE users SET employee_id = (SELECT id FROM employees WHERE employee_no = 'SMK-DPJP'), must_change_password = FALSE WHERE username = 'superadmin';

INSERT INTO users (username, password_hash, full_name, role_id, employee_id, must_change_password)
SELECT v.username, su.password_hash, v.full_name, r.id, e.id, FALSE
FROM (VALUES
  ('smk_ppds', 'dr. Rina Ppds', 'DOKTER', 'SMK-PPDS'),
  ('smk_perawat', 'Sari Perawat', 'PERAWAT', 'SMK-NURSE'),
  ('smk_analis', 'Dewi Analis', 'ANALIS_LAB', 'SMK-ANALIS'),
  ('smk_gizi', 'Tono Gizi', 'GIZI', 'SMK-GIZI')
) AS v(username, full_name, role_code, emp_no)
JOIN roles r ON r.code = v.role_code
JOIN employees e ON e.employee_no = v.emp_no
CROSS JOIN (SELECT password_hash FROM users WHERE username = 'superadmin') su
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.username = v.username);

-- ------------------------------------------------------------ pasien & kunjungan
INSERT INTO patients (medical_record_no, full_name, gender, birth_date)
VALUES ('SMK-000001', 'Pasien Smoke Uji', 'L', DATE '1975-03-14')
ON CONFLICT DO NOTHING;

-- RJ: sedang diperiksa dokter (DPJP), poli Bedah Umum
INSERT INTO registrations (registration_no, patient_id, visit_type, payer_id, payer_type, polyclinic_id, doctor_id, status, registration_at)
SELECT 'SMK-RJ-0001', p.id, 'RAWAT_JALAN', py.id, py.payer_type, pc.id, d.id, 'DIPERIKSA_DOKTER', now()
FROM patients p, payers py, polyclinics pc, doctors d JOIN employees e ON e.id = d.employee_id
WHERE p.medical_record_no = 'SMK-000001' AND py.code = 'UMUM' AND pc.code = 'POL-BDU' AND e.employee_no = 'SMK-DPJP'
  AND NOT EXISTS (SELECT 1 FROM registrations r WHERE r.registration_no = 'SMK-RJ-0001');

-- Rawat inap 3 hari lalu (agar uji pencarian lab tidak hanya "hari ini")
INSERT INTO registrations (registration_no, patient_id, visit_type, payer_id, payer_type, doctor_id, status, registration_at)
SELECT 'SMK-RI-0001', p.id, 'RAWAT_INAP', py.id, py.payer_type, d.id, 'DIRAWAT', now() - interval '3 days'
FROM patients p, payers py, doctors d JOIN employees e ON e.id = d.employee_id
WHERE p.medical_record_no = 'SMK-000001' AND py.code = 'UMUM' AND e.employee_no = 'SMK-DPJP'
  AND NOT EXISTS (SELECT 1 FROM registrations r WHERE r.registration_no = 'SMK-RI-0001');

INSERT INTO admissions (registration_id, patient_id, admission_no, admitted_at, dpjp_id, diagnosis_on_admit, status)
SELECT r.id, r.patient_id, 'SMK-ADM-0001', r.registration_at, r.doctor_id, 'Kolelitiasis simptomatik', 'DIRAWAT'
FROM registrations r WHERE r.registration_no = 'SMK-RI-0001'
  AND NOT EXISTS (SELECT 1 FROM admissions a WHERE a.admission_no = 'SMK-ADM-0001');

INSERT INTO bed_assignments (admission_id, bed_id, start_at, reason)
SELECT a.id, b.id, a.admitted_at, 'MASUK'
FROM admissions a
CROSS JOIN LATERAL (SELECT b.id FROM beds b JOIN wards w ON w.id = b.ward_id
                    WHERE w.code = 'W-K1' AND b.status = 'AVAILABLE' AND b.deleted_at IS NULL ORDER BY b.id LIMIT 1) b
WHERE a.admission_no = 'SMK-ADM-0001'
  AND NOT EXISTS (SELECT 1 FROM bed_assignments x WHERE x.admission_id = a.id AND x.end_at IS NULL);

UPDATE beds SET status = 'OCCUPIED'
WHERE id IN (SELECT ba.bed_id FROM bed_assignments ba JOIN admissions a ON a.id = ba.admission_id WHERE a.admission_no = 'SMK-ADM-0001' AND ba.end_at IS NULL);

COMMIT;

SELECT 'employees', count(*) FROM employees WHERE employee_no LIKE 'SMK-%'
UNION ALL SELECT 'doctors', count(*) FROM doctors d JOIN employees e ON e.id = d.employee_id WHERE e.employee_no LIKE 'SMK-%'
UNION ALL SELECT 'users', count(*) FROM users WHERE username LIKE 'smk_%' OR (username = 'superadmin' AND employee_id IS NOT NULL)
UNION ALL SELECT 'registrations', count(*) FROM registrations WHERE registration_no LIKE 'SMK-%'
UNION ALL SELECT 'bed_assignments', count(*) FROM bed_assignments ba JOIN admissions a ON a.id = ba.admission_id WHERE a.admission_no = 'SMK-ADM-0001';

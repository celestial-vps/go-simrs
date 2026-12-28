-- =============================================================================
-- 000024 : Fase 4B - Pelayanan medis (RME, IGD, Ranap/ICU, OK, Lab, Radiologi, Gizi)
--   * kolom tanda tangan elektronik & jenis entri CPPT, tautan supervisi PPDS
--   * permission baru (rme.verify, ranap.*, operasi.*) + hak Superadmin & role klinis
--   * menu sidebar diarahkan ke halaman Fase 4B
--   * loket Nurse Station / Ruang Periksa per cluster antrean
--   * master awal: ICD-10, ICD-9-CM, pemeriksaan lab, radiologi, kamar operasi, obat dasar
-- =============================================================================

ALTER TABLE cppt_entries
    ADD COLUMN entry_type VARCHAR(15) NOT NULL DEFAULT 'CPPT' CHECK (entry_type IN ('CPPT','VISITE','SERAH_TERIMA','KONSUL')),
    ADD COLUMN signed_by BIGINT REFERENCES employees(id),
    ADD COLUMN signed_at TIMESTAMPTZ,
    ADD COLUMN signature_hash VARCHAR(64);

ALTER TABLE trainee_supervisions
    ADD COLUMN cppt_entry_id BIGINT REFERENCES cppt_entries(id),
    ADD COLUMN prescription_id BIGINT REFERENCES prescriptions(id),
    ADD COLUMN verified_by BIGINT REFERENCES employees(id),
    ADD COLUMN signature_hash VARCHAR(64);
CREATE INDEX idx_trainee_supervisions_cppt ON trainee_supervisions (cppt_entry_id);
CREATE INDEX idx_trainee_supervisions_rx ON trainee_supervisions (prescription_id);

ALTER TABLE medical_resumes
    ADD COLUMN signed_by BIGINT REFERENCES employees(id),
    ADD COLUMN signature_hash VARCHAR(64);

ALTER TABLE operation_reports ADD COLUMN signature_hash VARCHAR(64);
ALTER TABLE rad_reports ADD COLUMN signature_hash VARCHAR(64);
CREATE UNIQUE INDEX uq_operation_reports_schedule ON operation_reports (or_schedule_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_rad_reports_order ON rad_reports (order_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_lab_results_item_param ON lab_results (order_item_id, parameter_id);
CREATE UNIQUE INDEX uq_triage_registration ON triage_records (registration_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_ventilator_reg_time ON ventilator_records (registration_id, recorded_at) WHERE deleted_at IS NULL;

-- ------------------------- Permission -------------------------
INSERT INTO permissions (code, module, action, description)
SELECT m.module || '.' || a.action, m.module, a.action, initcap(replace(m.module, '_', ' ')) || ' - ' || a.action
FROM (VALUES ('ranap'), ('operasi')) AS m(module)
CROSS JOIN (VALUES ('view'),('create'),('update'),('delete'),('approve'),('export')) AS a(action)
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (code, module, action, description) VALUES
 ('rme.verify', 'rme', 'verify', 'Verifikasi & tanda tangan DPJP atas draf PPDS/Koas')
ON CONFLICT (code) DO NOTHING;

-- Superadmin selalu memiliki seluruh permission.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.code = 'SUPERADMIN'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT DISTINCT r.id, p.id
FROM (VALUES
 ('DOKTER','ranap.%'),('DOKTER','operasi.%'),('DOKTER','rme.verify'),('DOKTER','gizi.view'),('DOKTER','gizi.create'),
 -- Ekspertise radiologi / validasi & PA: backend tetap membatasi ke dokter Sp.Rad (is_radiologist) / Sp.PK-PA (is_pathologist).
 ('DOKTER','radiologi.update'),('DOKTER','radiologi.approve'),('DOKTER','lab.update'),('DOKTER','lab.approve'),
 ('PERAWAT','ranap.%'),('PERAWAT','operasi.view'),('PERAWAT','operasi.create'),('PERAWAT','operasi.update'),
 ('BIDAN','ranap.%'),('GIZI','ranap.view'),('APOTEKER','ranap.view'),
 ('DIREKTUR','ranap.view'),('DIREKTUR','ranap.export'),('DIREKTUR','operasi.view'),('DIREKTUR','operasi.export')
) AS v(role_code, pat)
JOIN roles r ON r.code = v.role_code
JOIN permissions p ON p.code LIKE v.pat
ON CONFLICT DO NOTHING;

-- ------------------------- Menu -------------------------
UPDATE menus SET title = 'Nurse Station (Skrining)', path = '/klinis/nurse-station', permission_code = 'rme.view', icon = 'clipboard-list' WHERE code = 'rj_antrean';
UPDATE menus SET title = 'Pemeriksaan Dokter (RME)', path = '/klinis/poliklinik', permission_code = 'rme.view' WHERE code = 'rj_rme';
UPDATE menus SET title = 'Supervisi PPDS (DPJP)', path = '/klinis/supervisi-ppds', permission_code = 'rme.verify', icon = 'badge-check' WHERE code = 'rj_konsul';
UPDATE menus SET path = '/klinis/igd' WHERE code = 'igd_triase';
UPDATE menus SET path = '/klinis/rawat-inap', permission_code = 'ranap.view' WHERE code = 'ri_rawat_inap';
UPDATE menus SET path = '/klinis/icu' WHERE code = 'ri_icu';
UPDATE menus SET path = '/penunjang/kamar-operasi', permission_code = 'operasi.view' WHERE code = 'bp_ok';
UPDATE menus SET path = '/penunjang/laboratorium', title = 'Laboratorium & Bank Darah' WHERE code = 'lr_lab';
UPDATE menus SET path = '/penunjang/gizi', title = 'Diet Pasien (Gizi)' WHERE code = 'nm_gizi';
UPDATE menus SET permission_code = 'rme.view' WHERE code = 'rawat_jalan';
UPDATE menus SET permission_code = 'operasi.view' WHERE code = 'bedah_penunjang';
-- Menu tanpa halaman (dibuat di fase berikutnya) disembunyikan agar tidak berujung "Belum tersedia".
UPDATE menus SET is_active = FALSE WHERE code IN ('lr_darah','ri_vk','bp_cathlab','bp_endoskopi','bp_hd','bp_radioterapi','bp_rehab');

-- ------------------------- Loket klinis per cluster -------------------------
INSERT INTO queue_counters (cluster_id, code, name)
SELECT c.id, v.prefix || '-' || c.code, v.name
FROM queue_clusters c
CROSS JOIN (VALUES ('NS', 'Nurse Station'), ('RP', 'Ruang Periksa Dokter')) AS v(prefix, name)
WHERE c.code IN ('POLI_REGULER','SUBSPESIALIS','EKSEKUTIF')
ON CONFLICT (code) DO NOTHING;

-- ------------------------- ICD-10 (kode yang sering dipakai) -------------------------
-- Daftar lengkap WHO/Kemenkes dapat diimpor: \copy icd10_codes(code,name_en,name_id,chapter) FROM 'icd10.csv' CSV HEADER
INSERT INTO icd10_codes (code, name_en, name_id, chapter) VALUES
 ('A09','Diarrhoea and gastroenteritis of presumed infectious origin','Diare dan gastroenteritis','I'),
 ('A15.0','Tuberculosis of lung, confirmed by sputum microscopy','TB paru BTA positif','I'),
 ('A90','Dengue fever','Demam dengue','I'),
 ('A91','Dengue haemorrhagic fever','Demam berdarah dengue','I'),
 ('A01.0','Typhoid fever','Demam tifoid','I'),
 ('B20','HIV disease resulting in infectious and parasitic diseases','Penyakit HIV','I'),
 ('B35.4','Tinea corporis','Tinea korporis','I'),
 ('B86','Scabies','Skabies','I'),
 ('C50.9','Malignant neoplasm of breast, unspecified','Kanker payudara','II'),
 ('C34.9','Malignant neoplasm of bronchus or lung, unspecified','Kanker paru','II'),
 ('D50.9','Iron deficiency anaemia, unspecified','Anemia defisiensi besi','III'),
 ('D64.9','Anaemia, unspecified','Anemia','III'),
 ('E10.9','Type 1 diabetes mellitus without complications','DM tipe 1','IV'),
 ('E11.9','Type 2 diabetes mellitus without complications','DM tipe 2 tanpa komplikasi','IV'),
 ('E11.6','Type 2 diabetes mellitus with other specified complications','DM tipe 2 dengan komplikasi','IV'),
 ('E78.5','Hyperlipidaemia, unspecified','Hiperlipidemia','IV'),
 ('E05.9','Thyrotoxicosis, unspecified','Hipertiroid','IV'),
 ('E44.0','Moderate protein-energy malnutrition','Gizi kurang','IV'),
 ('F20.9','Schizophrenia, unspecified','Skizofrenia','V'),
 ('F32.9','Depressive episode, unspecified','Episode depresi','V'),
 ('G40.9','Epilepsy, unspecified','Epilepsi','VI'),
 ('G43.9','Migraine, unspecified','Migren','VI'),
 ('H10.9','Conjunctivitis, unspecified','Konjungtivitis','VII'),
 ('H25.9','Senile cataract, unspecified','Katarak senilis','VII'),
 ('H40.9','Glaucoma, unspecified','Glaukoma','VII'),
 ('H52.1','Myopia','Miopia','VII'),
 ('H66.9','Otitis media, unspecified','Otitis media','VIII'),
 ('I10','Essential (primary) hypertension','Hipertensi esensial','IX'),
 ('I11.9','Hypertensive heart disease without heart failure','Penyakit jantung hipertensi','IX'),
 ('I20.9','Angina pectoris, unspecified','Angina pektoris','IX'),
 ('I21.9','Acute myocardial infarction, unspecified','Infark miokard akut','IX'),
 ('I50.9','Heart failure, unspecified','Gagal jantung','IX'),
 ('I63.9','Cerebral infarction, unspecified','Stroke infark','IX'),
 ('I61.9','Intracerebral haemorrhage, unspecified','Stroke perdarahan','IX'),
 ('J00','Acute nasopharyngitis [common cold]','Nasofaringitis akut','X'),
 ('J02.9','Acute pharyngitis, unspecified','Faringitis akut','X'),
 ('J03.9','Acute tonsillitis, unspecified','Tonsilitis akut','X'),
 ('J06.9','Acute upper respiratory infection, unspecified','ISPA','X'),
 ('J18.9','Pneumonia, unspecified','Pneumonia','X'),
 ('J44.9','Chronic obstructive pulmonary disease, unspecified','PPOK','X'),
 ('J45.9','Asthma, unspecified','Asma','X'),
 ('J32.9','Chronic sinusitis, unspecified','Sinusitis kronis','X'),
 ('K02.9','Dental caries, unspecified','Karies gigi','XI'),
 ('K04.0','Pulpitis','Pulpitis','XI'),
 ('K05.1','Chronic gingivitis','Gingivitis kronis','XI'),
 ('K21.9','Gastro-oesophageal reflux disease without oesophagitis','GERD','XI'),
 ('K29.7','Gastritis, unspecified','Gastritis','XI'),
 ('K35.8','Acute appendicitis, other and unspecified','Apendisitis akut','XI'),
 ('K40.9','Unilateral or unspecified inguinal hernia','Hernia inguinalis','XI'),
 ('K74.6','Other and unspecified cirrhosis of liver','Sirosis hati','XI'),
 ('K80.2','Calculus of gallbladder without cholecystitis','Kolelitiasis','XI'),
 ('L20.9','Atopic dermatitis, unspecified','Dermatitis atopik','XII'),
 ('L30.9','Dermatitis, unspecified','Dermatitis','XII'),
 ('L40.0','Psoriasis vulgaris','Psoriasis vulgaris','XII'),
 ('L50.9','Urticaria, unspecified','Urtikaria','XII'),
 ('L70.0','Acne vulgaris','Akne vulgaris','XII'),
 ('M10.9','Gout, unspecified','Gout','XIII'),
 ('M17.9','Gonarthrosis, unspecified','Osteoartritis lutut','XIII'),
 ('M54.5','Low back pain','Nyeri punggung bawah','XIII'),
 ('M06.9','Rheumatoid arthritis, unspecified','Artritis reumatoid','XIII'),
 ('N18.5','Chronic kidney disease, stage 5','Penyakit ginjal kronis stadium 5','XIV'),
 ('N20.0','Calculus of kidney','Batu ginjal','XIV'),
 ('N39.0','Urinary tract infection, site not specified','Infeksi saluran kemih','XIV'),
 ('N40','Hyperplasia of prostate','Pembesaran prostat (BPH)','XIV'),
 ('O80.9','Single spontaneous delivery, unspecified','Persalinan spontan tunggal','XV'),
 ('O82.9','Delivery by caesarean section, unspecified','Persalinan dengan seksio sesarea','XV'),
 ('O14.9','Pre-eclampsia, unspecified','Preeklampsia','XV'),
 ('Z34.9','Supervision of normal pregnancy, unspecified','Pemeriksaan kehamilan normal','XXI'),
 ('P07.3','Other preterm infants','Bayi prematur','XVI'),
 ('P59.9','Neonatal jaundice, unspecified','Ikterus neonatorum','XVI'),
 ('R50.9','Fever, unspecified','Demam','XVIII'),
 ('R51','Headache','Sakit kepala','XVIII'),
 ('R10.4','Other and unspecified abdominal pain','Nyeri perut','XVIII'),
 ('R57.0','Cardiogenic shock','Syok kardiogenik','XVIII'),
 ('A41.9','Sepsis, unspecified','Sepsis','I'),
 ('S06.0','Concussion','Komosio serebri','XIX'),
 ('S52.5','Fracture of lower end of radius','Fraktur radius distal','XIX'),
 ('S72.0','Fracture of neck of femur','Fraktur kolum femur','XIX'),
 ('T14.1','Open wound of unspecified body region','Luka terbuka','XIX'),
 ('T78.4','Allergy, unspecified','Alergi','XIX'),
 ('Z00.0','General medical examination','Pemeriksaan kesehatan umum (MCU)','XXI'),
 ('Z09.9','Follow-up examination after unspecified treatment','Kontrol pasca pengobatan','XXI'),
 ('Z51.1','Chemotherapy session for neoplasm','Sesi kemoterapi','XXI'),
 ('Z49.1','Extracorporeal dialysis','Hemodialisis','XXI')
ON CONFLICT (code) DO NOTHING;

INSERT INTO icd9cm_codes (code, name_en, name_id) VALUES
 ('89.03','Interview and evaluation, described as comprehensive','Pemeriksaan & evaluasi komprehensif'),
 ('89.7','General physical examination','Pemeriksaan fisik umum'),
 ('89.52','Electrocardiogram','Elektrokardiografi (EKG)'),
 ('93.94','Respiratory medication administered by nebulizer','Nebulisasi'),
 ('96.04','Insertion of endotracheal tube','Intubasi endotrakeal'),
 ('96.71','Continuous invasive mechanical ventilation < 96 hours','Ventilasi mekanik < 96 jam'),
 ('96.72','Continuous invasive mechanical ventilation >= 96 hours','Ventilasi mekanik >= 96 jam'),
 ('99.60','Cardiopulmonary resuscitation, not otherwise specified','Resusitasi jantung paru'),
 ('99.04','Transfusion of packed cells','Transfusi PRC'),
 ('99.15','Parenteral infusion of nutritional substances','Nutrisi parenteral'),
 ('99.25','Injection or infusion of cancer chemotherapeutic substance','Pemberian kemoterapi'),
 ('38.93','Venous catheterization, not elsewhere classified','Pemasangan kateter vena'),
 ('57.94','Insertion of indwelling urinary catheter','Pemasangan kateter urin'),
 ('86.22','Excisional debridement of wound','Debridemen luka'),
 ('86.59','Closure of skin and subcutaneous tissue of other sites','Penjahitan luka (hecting)'),
 ('86.04','Other incision with drainage of skin','Insisi & drainase abses'),
 ('47.09','Other appendectomy','Apendektomi'),
 ('47.01','Laparoscopic appendectomy','Apendektomi laparoskopi'),
 ('51.23','Laparoscopic cholecystectomy','Kolesistektomi laparoskopi'),
 ('53.00','Unilateral repair of inguinal hernia','Herniorafi inguinal'),
 ('74.1','Low cervical cesarean section','Seksio sesarea transperitoneal profunda'),
 ('73.59','Other manually assisted delivery','Persalinan normal dibantu'),
 ('13.41','Phacoemulsification and aspiration of cataract','Fakoemulsifikasi katarak'),
 ('13.71','Insertion of intraocular lens prosthesis at time of cataract extraction','Pemasangan IOL'),
 ('28.2','Tonsillectomy without adenoidectomy','Tonsilektomi'),
 ('20.01','Myringotomy with insertion of tube','Miringotomi'),
 ('23.09','Extraction of other tooth','Ekstraksi gigi'),
 ('23.2','Restoration of tooth by filling','Penambalan gigi'),
 ('23.70','Root canal, not otherwise specified','Perawatan saluran akar'),
 ('96.54','Dental scaling, polishing, and debridement','Scaling gigi'),
 ('79.35','Open reduction of fracture with internal fixation, femur','ORIF femur'),
 ('79.32','Open reduction of fracture with internal fixation, radius and ulna','ORIF radius/ulna'),
 ('81.54','Total knee replacement','Total knee replacement'),
 ('85.41','Unilateral simple mastectomy','Mastektomi sederhana unilateral'),
 ('60.29','Other transurethral prostatectomy','TURP'),
 ('39.95','Hemodialysis','Hemodialisis'),
 ('45.13','Other endoscopy of small intestine','Endoskopi saluran cerna atas'),
 ('45.23','Colonoscopy','Kolonoskopi'),
 ('88.72','Diagnostic ultrasound of heart','Ekokardiografi'),
 ('87.44','Routine chest x-ray, so described','Rontgen toraks'),
 ('88.38','Other computerized axial tomography','CT scan'),
 ('88.91','Magnetic resonance imaging of brain and brain stem','MRI kepala'),
 ('93.39','Other physical therapy','Fisioterapi'),
 ('86.11','Closed biopsy of skin and subcutaneous tissue','Biopsi kulit'),
 ('99.29','Injection or infusion of other therapeutic or prophylactic substance','Injeksi terapi')
ON CONFLICT (code) DO NOTHING;

-- ------------------------- Laboratorium -------------------------
INSERT INTO lab_tests (code, name, discipline, category, specimen_type, container_type, tat_minutes)
SELECT v.* FROM (VALUES
 ('DL','Darah Lengkap','HEMATOLOGI','Hematologi rutin','Darah EDTA','Tabung ungu (EDTA)',60),
 ('GDS','Gula Darah Sewaktu','KIMIA','Kimia klinik','Serum','Tabung merah',30),
 ('GDP','Gula Darah Puasa','KIMIA','Kimia klinik','Serum','Tabung merah',30),
 ('HBA1C','HbA1c','KIMIA','Kimia klinik','Darah EDTA','Tabung ungu (EDTA)',120),
 ('FGJ','Fungsi Ginjal (Ureum, Kreatinin)','KIMIA','Kimia klinik','Serum','Tabung merah',60),
 ('FHT','Fungsi Hati (SGOT, SGPT)','KIMIA','Kimia klinik','Serum','Tabung merah',60),
 ('LIPID','Profil Lipid','KIMIA','Kimia klinik','Serum','Tabung merah',90),
 ('ELEK','Elektrolit (Na, K, Cl)','KIMIA','Kimia klinik','Serum','Tabung merah',45),
 ('UL','Urinalisis Lengkap','URINALISIS','Urin rutin','Urin','Pot urin',45),
 ('NS1','Dengue NS1 Antigen','IMUNOLOGI','Serologi','Serum','Tabung merah',60),
 ('KULTUR_DARAH','Kultur & Sensitivitas Darah','MIKROBIOLOGI','Mikrobiologi','Darah','Botol kultur',4320),
 ('KULTUR_URIN','Kultur & Sensitivitas Urin','MIKROBIOLOGI','Mikrobiologi','Urin','Pot steril',4320),
 ('HPA','Histopatologi Jaringan','PATOLOGI_ANATOMI','Patologi anatomi','Jaringan','Pot formalin',7200),
 ('GOLDA','Golongan Darah ABO & Rhesus','HEMATOLOGI','Bank darah','Darah EDTA','Tabung ungu (EDTA)',30)
) AS v(code, name, discipline, category, specimen_type, container_type, tat_minutes)
WHERE NOT EXISTS (SELECT 1 FROM lab_tests t WHERE t.code = v.code AND t.deleted_at IS NULL);

INSERT INTO lab_parameters (test_id, code, name, unit, result_type, decimals, critical_low, critical_high, sort_order)
SELECT t.id, v.code, v.name, v.unit, v.rtype, v.dec, v.clow, v.chigh, v.sort
FROM (VALUES
 ('DL','HB','Hemoglobin','g/dL','NUMERIK',1,7.0,20.0,1),
 ('DL','HT','Hematokrit','%','NUMERIK',1,20.0,60.0,2),
 ('DL','LEU','Leukosit','10^3/uL','NUMERIK',2,2.0,30.0,3),
 ('DL','TROM','Trombosit','10^3/uL','NUMERIK',0,50,1000,4),
 ('DL','ERI','Eritrosit','10^6/uL','NUMERIK',2,NULL,NULL,5),
 ('GDS','GDS','Glukosa sewaktu','mg/dL','NUMERIK',0,50,400,1),
 ('GDP','GDP','Glukosa puasa','mg/dL','NUMERIK',0,50,400,1),
 ('HBA1C','HBA1C','HbA1c','%','NUMERIK',1,NULL,NULL,1),
 ('FGJ','UREUM','Ureum','mg/dL','NUMERIK',0,NULL,200,1),
 ('FGJ','KREA','Kreatinin','mg/dL','NUMERIK',2,NULL,7.0,2),
 ('FHT','SGOT','SGOT (AST)','U/L','NUMERIK',0,NULL,1000,1),
 ('FHT','SGPT','SGPT (ALT)','U/L','NUMERIK',0,NULL,1000,2),
 ('LIPID','CHOL','Kolesterol total','mg/dL','NUMERIK',0,NULL,NULL,1),
 ('LIPID','TG','Trigliserida','mg/dL','NUMERIK',0,NULL,NULL,2),
 ('LIPID','HDL','HDL','mg/dL','NUMERIK',0,NULL,NULL,3),
 ('LIPID','LDL','LDL','mg/dL','NUMERIK',0,NULL,NULL,4),
 ('ELEK','NA','Natrium','mmol/L','NUMERIK',0,120,160,1),
 ('ELEK','K','Kalium','mmol/L','NUMERIK',1,2.5,6.5,2),
 ('ELEK','CL','Klorida','mmol/L','NUMERIK',0,NULL,NULL,3),
 ('UL','WARNA','Warna','','TEKS',0,NULL,NULL,1),
 ('UL','PROT','Protein urin','','PILIHAN',0,NULL,NULL,2),
 ('UL','GLU_U','Glukosa urin','','PILIHAN',0,NULL,NULL,3),
 ('UL','LEU_U','Leukosit sedimen','/LPB','NUMERIK',0,NULL,NULL,4),
 ('NS1','NS1','Dengue NS1','','PILIHAN',0,NULL,NULL,1),
 ('GOLDA','ABO','Golongan darah','','PILIHAN',0,NULL,NULL,1),
 ('GOLDA','RH','Rhesus','','PILIHAN',0,NULL,NULL,2)
) AS v(test_code, code, name, unit, rtype, dec, clow, chigh, sort)
JOIN lab_tests t ON t.code = v.test_code AND t.deleted_at IS NULL
ON CONFLICT (test_id, code) DO NOTHING;

INSERT INTO lab_reference_ranges (parameter_id, gender, age_min_days, age_max_days, low_value, high_value, text_range)
SELECT p.id, v.gender, v.amin, v.amax, v.low, v.high, v.txt
FROM (VALUES
 ('DL','HB','L',6570,43800,13.0,17.0,NULL),('DL','HB','P',6570,43800,12.0,15.0,NULL),('DL','HB',NULL,0,6569,11.0,14.5,NULL),
 ('DL','HT','L',6570,43800,40.0,50.0,NULL),('DL','HT','P',6570,43800,35.0,45.0,NULL),
 ('DL','LEU',NULL,0,43800,4.0,10.0,NULL),('DL','TROM',NULL,0,43800,150,400,NULL),('DL','ERI',NULL,0,43800,4.0,5.5,NULL),
 ('GDS','GDS',NULL,0,43800,70,140,NULL),('GDP','GDP',NULL,0,43800,70,100,NULL),('HBA1C','HBA1C',NULL,0,43800,4.0,5.6,NULL),
 ('FGJ','UREUM',NULL,0,43800,10,50,NULL),('FGJ','KREA','L',0,43800,0.7,1.3,NULL),('FGJ','KREA','P',0,43800,0.6,1.1,NULL),
 ('FHT','SGOT',NULL,0,43800,0,40,NULL),('FHT','SGPT',NULL,0,43800,0,41,NULL),
 ('LIPID','CHOL',NULL,0,43800,0,200,NULL),('LIPID','TG',NULL,0,43800,0,150,NULL),('LIPID','HDL',NULL,0,43800,40,100,NULL),('LIPID','LDL',NULL,0,43800,0,130,NULL),
 ('ELEK','NA',NULL,0,43800,135,145,NULL),('ELEK','K',NULL,0,43800,3.5,5.0,NULL),('ELEK','CL',NULL,0,43800,98,107,NULL),
 ('UL','PROT',NULL,0,43800,NULL,NULL,'Negatif'),('UL','GLU_U',NULL,0,43800,NULL,NULL,'Negatif'),('UL','LEU_U',NULL,0,43800,0,5,NULL),
 ('NS1','NS1',NULL,0,43800,NULL,NULL,'Negatif')
) AS v(test_code, code, gender, amin, amax, low, high, txt)
JOIN lab_tests t ON t.code = v.test_code AND t.deleted_at IS NULL
JOIN lab_parameters p ON p.test_id = t.id AND p.code = v.code
WHERE NOT EXISTS (SELECT 1 FROM lab_reference_ranges r WHERE r.parameter_id = p.id);

-- ------------------------- Radiologi -------------------------
INSERT INTO rad_exams (code, name, modality, body_part, contrast_required, est_minutes)
SELECT v.* FROM (VALUES
 ('XR-THX','Rontgen Thorax PA','CR','Thorax',FALSE,10),
 ('XR-THX-AP','Rontgen Thorax AP (bedside)','DX','Thorax',FALSE,15),
 ('XR-ABD','Rontgen Abdomen 3 Posisi','CR','Abdomen',FALSE,20),
 ('XR-EXT','Rontgen Ekstremitas','CR','Ekstremitas',FALSE,10),
 ('XR-VERT','Rontgen Vertebra Lumbosakral','CR','Vertebra',FALSE,15),
 ('US-ABD','USG Abdomen','US','Abdomen',FALSE,30),
 ('US-OBG','USG Obstetri','US','Pelvis',FALSE,20),
 ('US-MAM','USG Mammae','US','Mammae',FALSE,20),
 ('CT-HEAD','CT Scan Kepala Non Kontras','CT','Kepala',FALSE,15),
 ('CT-HEAD-C','CT Scan Kepala Kontras','CT','Kepala',TRUE,30),
 ('CT-THX-C','CT Scan Thorax Kontras','CT','Thorax',TRUE,30),
 ('CT-ABD-C','CT Scan Abdomen Kontras','CT','Abdomen',TRUE,40),
 ('MR-BRAIN','MRI Kepala','MR','Kepala',FALSE,45),
 ('MR-LSP','MRI Lumbosakral','MR','Vertebra',FALSE,45),
 ('MG-BIL','Mammografi Bilateral','MG','Mammae',FALSE,20)
) AS v(code, name, modality, body_part, contrast, est)
WHERE NOT EXISTS (SELECT 1 FROM rad_exams e WHERE e.code = v.code AND e.deleted_at IS NULL);

-- ------------------------- Kamar operasi -------------------------
INSERT INTO operating_rooms (code, name, room_type) VALUES
 ('OK-1','Kamar Operasi 1','OK_UMUM'),('OK-2','Kamar Operasi 2','OK_UMUM'),('OK-3','Kamar Operasi 3 (Ortopedi)','OK_ORTHO'),
 ('OK-4','Kamar Operasi 4 (Mata)','OK_MATA'),('OK-5','Kamar Operasi 5 (Obgyn)','OK_OBGYN'),('OK-CITO','Kamar Operasi Cito','OK_CITO')
ON CONFLICT (code) DO NOTHING;

-- ------------------------- Obat dasar untuk e-Resep (Master lengkap di Fase 5) -------------------------
INSERT INTO drug_items (code, name, generic_name, dosage_form, strength_value, strength_unit, base_unit, formulary_type, drug_class, is_high_alert, is_lasa, selling_price)
SELECT v.* FROM (VALUES
 ('OBT-PCT500','Paracetamol 500 mg','Paracetamol','TABLET',500,'mg','tablet','FORNAS_BPJS','BEBAS',FALSE,FALSE,500.00),
 ('OBT-AMX500','Amoxicillin 500 mg','Amoxicillin','KAPSUL',500,'mg','kapsul','FORNAS_BPJS','KERAS',FALSE,FALSE,900.00),
 ('OBT-CFX500','Ciprofloxacin 500 mg','Ciprofloxacin','TABLET',500,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,1200.00),
 ('OBT-MTF500','Metformin 500 mg','Metformin','TABLET',500,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,400.00),
 ('OBT-GLM2','Glimepiride 2 mg','Glimepiride','TABLET',2,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,700.00),
 ('OBT-AML5','Amlodipine 5 mg','Amlodipine','TABLET',5,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,TRUE,600.00),
 ('OBT-AML10','Amlodipine 10 mg','Amlodipine','TABLET',10,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,TRUE,900.00),
 ('OBT-CPT25','Captopril 25 mg','Captopril','TABLET',25,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,300.00),
 ('OBT-SIM20','Simvastatin 20 mg','Simvastatin','TABLET',20,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,500.00),
 ('OBT-OMZ20','Omeprazole 20 mg','Omeprazole','KAPSUL',20,'mg','kapsul','FORNAS_BPJS','KERAS',FALSE,FALSE,800.00),
 ('OBT-RNT150','Ranitidine 150 mg','Ranitidine','TABLET',150,'mg','tablet','FORMULARIUM_RS','KERAS',FALSE,FALSE,400.00),
 ('OBT-CTM4','Chlorpheniramine 4 mg','Chlorpheniramine','TABLET',4,'mg','tablet','FORNAS_BPJS','BEBAS_TERBATAS',FALSE,FALSE,150.00),
 ('OBT-CTZ10','Cetirizine 10 mg','Cetirizine','TABLET',10,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,500.00),
 ('OBT-IBU400','Ibuprofen 400 mg','Ibuprofen','TABLET',400,'mg','tablet','FORNAS_BPJS','BEBAS_TERBATAS',FALSE,FALSE,450.00),
 ('OBT-ASP80','Asam Asetilsalisilat 80 mg','Acetylsalicylic acid','TABLET',80,'mg','tablet','FORNAS_BPJS','BEBAS',FALSE,FALSE,300.00),
 ('OBT-CLP75','Clopidogrel 75 mg','Clopidogrel','TABLET',75,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,1500.00),
 ('OBT-WRF2','Warfarin 2 mg','Warfarin','TABLET',2,'mg','tablet','FORNAS_BPJS','KERAS',TRUE,FALSE,1000.00),
 ('OBT-INS-R','Insulin Regular 100 IU/mL','Insulin regular','INJEKSI',100,'IU/mL','vial','FORNAS_BPJS','KERAS',TRUE,FALSE,95000.00),
 ('OBT-KCL25','Kalium Klorida 25 mEq/25 mL','Potassium chloride','INJEKSI',25,'mEq','ampul','FORNAS_BPJS','KERAS',TRUE,FALSE,15000.00),
 ('OBT-CTX1G','Ceftriaxone 1 g','Ceftriaxone','INJEKSI',1,'g','vial','FORNAS_BPJS','KERAS',FALSE,FALSE,12000.00),
 ('OBT-RL500','Ringer Laktat 500 mL','Ringer lactate','INFUS',500,'mL','botol','FORNAS_BPJS','KERAS',FALSE,FALSE,9000.00),
 ('OBT-NS500','NaCl 0,9% 500 mL','Sodium chloride','INFUS',500,'mL','botol','FORNAS_BPJS','KERAS',FALSE,FALSE,8500.00),
 ('OBT-SALB','Salbutamol 2 mg','Salbutamol','TABLET',2,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,200.00),
 ('OBT-DEX05','Dexamethasone 0,5 mg','Dexamethasone','TABLET',0.5,'mg','tablet','FORNAS_BPJS','KERAS',FALSE,FALSE,150.00),
 ('OBT-MRF10','Morfin 10 mg/mL','Morphine','INJEKSI',10,'mg/mL','ampul','FORNAS_BPJS','NARKOTIKA',TRUE,FALSE,25000.00)
) AS v(code, name, generic_name, dosage_form, strength_value, strength_unit, base_unit, formulary_type, drug_class, is_high_alert, is_lasa, selling_price)
WHERE NOT EXISTS (SELECT 1 FROM drug_items d WHERE d.code = v.code AND d.deleted_at IS NULL);

INSERT INTO drug_interactions (drug_a_id, drug_b_id, severity, description, management)
SELECT LEAST(a.id, b.id), GREATEST(a.id, b.id), v.sev, v.descr, v.mgmt
FROM (VALUES
 ('OBT-WRF2','OBT-ASP80','MAJOR','Peningkatan risiko perdarahan (warfarin + aspirin)','Hindari kombinasi; bila perlu pantau INR ketat'),
 ('OBT-WRF2','OBT-IBU400','MAJOR','NSAID meningkatkan risiko perdarahan warfarin','Gunakan paracetamol sebagai analgesik'),
 ('OBT-CLP75','OBT-OMZ20','MODERATE','Omeprazole menurunkan aktivasi clopidogrel','Pertimbangkan pantoprazole'),
 ('OBT-SIM20','OBT-AML10','MODERATE','Amlodipine meningkatkan kadar simvastatin (risiko miopati)','Batasi simvastatin 20 mg/hari'),
 ('OBT-CPT25','OBT-KCL25','MAJOR','Risiko hiperkalemia (ACE inhibitor + kalium)','Pantau kalium serum')
) AS v(a_code, b_code, sev, descr, mgmt)
JOIN drug_items a ON a.code = v.a_code AND a.deleted_at IS NULL
JOIN drug_items b ON b.code = v.b_code AND b.deleted_at IS NULL
ON CONFLICT (drug_a_id, drug_b_id) DO NOTHING;

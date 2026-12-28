-- =============================================================================
-- 000020 : Seed master pendukung: profil RS, unit, bangsal/bed, antrean, shift, cuti, penjamin,
--          kelompok tarif, depo farmasi, gudang, diet, indikator mutu (INM), parkir,
--          template notifikasi, PTKP/TER/progresif PPh 21, komponen payroll, indeks remunerasi
-- =============================================================================

INSERT INTO hospital_profile (hospital_code, name, hospital_class, ownership, city, province)
VALUES ('0000000', 'Rumah Sakit Umum Tipe A (isi sesuai SK Kemenkes)', 'A', 'PEMERINTAH', NULL, NULL);

INSERT INTO ref_values (category, code, name, sort_order) VALUES
 ('AGAMA','ISLAM','Islam',1),('AGAMA','KRISTEN','Kristen Protestan',2),('AGAMA','KATOLIK','Katolik',3),('AGAMA','HINDU','Hindu',4),('AGAMA','BUDDHA','Buddha',5),('AGAMA','KONGHUCU','Konghucu',6),('AGAMA','LAINNYA','Kepercayaan/Lainnya',7),
 ('STATUS_KAWIN','BELUM','Belum Kawin',1),('STATUS_KAWIN','KAWIN','Kawin',2),('STATUS_KAWIN','CERAI_HIDUP','Cerai Hidup',3),('STATUS_KAWIN','CERAI_MATI','Cerai Mati',4),
 ('PENDIDIKAN','TIDAK_SEKOLAH','Tidak Sekolah',1),('PENDIDIKAN','SD','SD',2),('PENDIDIKAN','SMP','SMP',3),('PENDIDIKAN','SMA','SMA/SMK',4),('PENDIDIKAN','D3','Diploma',5),('PENDIDIKAN','S1','Sarjana',6),('PENDIDIKAN','S2','Magister',7),('PENDIDIKAN','S3','Doktor',8),
 ('HUBUNGAN_KELUARGA','AYAH','Ayah',1),('HUBUNGAN_KELUARGA','IBU','Ibu',2),('HUBUNGAN_KELUARGA','SUAMI','Suami',3),('HUBUNGAN_KELUARGA','ISTRI','Istri',4),('HUBUNGAN_KELUARGA','ANAK','Anak',5),('HUBUNGAN_KELUARGA','SAUDARA','Saudara',6),('HUBUNGAN_KELUARGA','LAINNYA','Lainnya',7),
 ('GOL_DARAH','A','A',1),('GOL_DARAH','B','B',2),('GOL_DARAH','AB','AB',3),('GOL_DARAH','O','O',4);

-- ------------------------- Unit organisasi -------------------------
INSERT INTO units (code, name, unit_type, cost_center_code) VALUES
 ('U-ADM',   'Admisi dan Rekam Medis',          'ADMINISTRASI','CC-ADM'),
 ('U-RJ',    'Instalasi Rawat Jalan',           'KLINIS','CC-RJ'),
 ('U-RI',    'Instalasi Rawat Inap',            'KLINIS','CC-RI'),
 ('U-IGD',   'Instalasi Gawat Darurat',         'KLINIS','CC-IGD'),
 ('U-ICU',   'Instalasi Perawatan Intensif',    'KLINIS','CC-ICU'),
 ('U-IBS',   'Instalasi Bedah Sentral',         'KLINIS','CC-OK'),
 ('U-VK',    'Kamar Bersalin dan PONEK',        'KLINIS','CC-VK'),
 ('U-LAB',   'Instalasi Laboratorium',          'PENUNJANG','CC-LAB'),
 ('U-RAD',   'Instalasi Radiologi',             'PENUNJANG','CC-RAD'),
 ('U-FARM',  'Instalasi Farmasi',               'PENUNJANG','CC-FARM'),
 ('U-HD',    'Unit Hemodialisis',               'PENUNJANG','CC-HD'),
 ('U-REHAB', 'Instalasi Rehabilitasi Medik',    'PENUNJANG','CC-REHAB'),
 ('U-BDRS',  'Bank Darah Rumah Sakit',          'PENUNJANG','CC-BDRS'),
 ('U-GIZI',  'Instalasi Gizi',                  'PENUNJANG','CC-GIZI'),
 ('U-CSSD',  'CSSD',                            'PENUNJANG','CC-CSSD'),
 ('U-LAUN',  'Laundry dan Linen',               'NON_MEDIS','CC-LAUN'),
 ('U-IPSRS', 'IPSRS',                           'NON_MEDIS','CC-IPSRS'),
 ('U-LOG',   'Logistik dan Gudang Umum',        'LOGISTIK','CC-LOG'),
 ('U-AMB',   'Ambulans dan Transportasi',       'NON_MEDIS','CC-AMB'),
 ('U-KANT',  'Kantin dan Kafetaria',            'KOMERSIAL','CC-KANT'),
 ('U-PARK',  'Parkir dan Keamanan',             'KOMERSIAL','CC-PARK'),
 ('U-TEN',   'Tenant dan Sewa Lahan',           'KOMERSIAL','CC-TEN'),
 ('U-IT',    'Teknologi Informasi (SIMRS)',     'ADMINISTRASI','CC-IT'),
 ('U-HRD',   'SDM dan Pendidikan',              'ADMINISTRASI','CC-HRD'),
 ('U-KEU',   'Keuangan dan Akuntansi',          'KEUANGAN','CC-KEU'),
 ('U-MUTU',  'Komite Mutu, PPI dan K3RS',       'ADMINISTRASI','CC-MUTU'),
 ('U-FOREN', 'Kedokteran Forensik dan Kamar Jenazah','PENUNJANG','CC-FOREN');

UPDATE cost_centers cc SET unit_id = u.id FROM units u WHERE u.cost_center_code = cc.code;

-- ------------------------- Bangsal, ruang, bed -------------------------
INSERT INTO wards (code, name, unit_id, ward_class, bpjs_class_code, gender_policy, is_critical_care)
SELECT v.code, v.name, u.id, v.cls, v.bpjs, v.gender, v.crit
FROM (VALUES
 ('W-VVIP', 'Paviliun VVIP',            'U-RI',  'VVIP',    'VVP',  'CAMPUR', FALSE),
 ('W-VIP',  'Paviliun VIP',             'U-RI',  'VIP',     'VIP',  'CAMPUR', FALSE),
 ('W-K1',   'Rawat Inap Kelas 1',       'U-RI',  'KELAS_1', '1',    'CAMPUR', FALSE),
 ('W-K2',   'Rawat Inap Kelas 2',       'U-RI',  'KELAS_2', '2',    'CAMPUR', FALSE),
 ('W-K3',   'Rawat Inap Kelas 3',       'U-RI',  'KELAS_3', '3',    'CAMPUR', FALSE),
 ('W-ISO',  'Ruang Isolasi',            'U-RI',  'ISOLASI', 'ISO',  'CAMPUR', FALSE),
 ('W-ICU',  'ICU',                      'U-ICU', 'ICU',     'ICU',  'CAMPUR', TRUE),
 ('W-ICCU', 'ICCU',                     'U-ICU', 'ICCU',    'ICC',  'CAMPUR', TRUE),
 ('W-NICU', 'NICU',                     'U-ICU', 'NICU',    'NIC',  'CAMPUR', TRUE),
 ('W-PICU', 'PICU',                     'U-ICU', 'PICU',    'PIC',  'CAMPUR', TRUE),
 ('W-HCU',  'HCU',                      'U-ICU', 'HCU',     'HCU',  'CAMPUR', TRUE),
 ('W-BURN', 'Burn Unit',                'U-ICU', 'BURN_UNIT','BRN', 'CAMPUR', TRUE),
 ('W-PERI', 'Perinatologi',             'U-RI',  'PERINATOLOGI','PER','CAMPUR', FALSE),
 ('W-VK',   'Kamar Bersalin',           'U-VK',  'VK',      'VK',   'PEREMPUAN', FALSE),
 ('W-IGD',  'Ruang Observasi IGD',      'U-IGD', 'IGD',     'IGD',  'CAMPUR', FALSE)
) AS v(code, name, unit_code, cls, bpjs, gender, crit)
JOIN units u ON u.code = v.unit_code;

-- Satu ruang per 4 bed (kelas 3/isolasi/IGD), satu ruang per bed untuk VVIP/VIP/ICU. Contoh kapasitas awal, sesuaikan dengan kondisi RS.
INSERT INTO rooms (ward_id, code, name, floor)
SELECT w.id, w.code || '-R' || lpad(g::text, 2, '0'), w.name || ' Ruang ' || g, ((g - 1) / 5 + 1)::text
FROM wards w
JOIN (VALUES ('W-VVIP',2),('W-VIP',6),('W-K1',6),('W-K2',6),('W-K3',8),('W-ISO',4),('W-ICU',8),('W-ICCU',6),('W-NICU',8),('W-PICU',6),('W-HCU',6),('W-BURN',4),('W-PERI',6),('W-VK',4),('W-IGD',10)) AS c(code, n) ON c.code = w.code
CROSS JOIN LATERAL generate_series(1, c.n) AS g;

INSERT INTO beds (room_id, ward_id, bed_code)
SELECT r.id, r.ward_id,
       CASE WHEN w.ward_class IN ('KELAS_3','KELAS_2') THEN r.code || '-B1' ELSE r.code || '-B1' END
FROM rooms r JOIN wards w ON w.id = r.ward_id;

-- Kelas 3: 3 bed tambahan per ruang (total 4 bed/ruang)
INSERT INTO beds (room_id, ward_id, bed_code)
SELECT r.id, r.ward_id, r.code || '-B' || b
FROM rooms r JOIN wards w ON w.id = r.ward_id
CROSS JOIN generate_series(2, 4) AS b
WHERE w.ward_class = 'KELAS_3';

-- ------------------------- Antrean multi-cluster -------------------------
INSERT INTO queue_clusters (code, name, prefix, display_color) VALUES
 ('POLI_REGULER','Poli Reguler','A','#0d9488'),
 ('SUBSPESIALIS','Poli Subspesialis','B','#0891b2'),
 ('EKSEKUTIF','Poli Eksekutif','E','#7c3aed'),
 ('FARMASI','Farmasi','F','#16a34a'),
 ('KASIR','Kasir','K','#d97706');

INSERT INTO queue_counters (cluster_id, code, name)
SELECT c.id, v.code, v.name FROM (VALUES
 ('POLI_REGULER','LOKET-ADM-1','Loket Pendaftaran 1'),('POLI_REGULER','LOKET-ADM-2','Loket Pendaftaran 2'),
 ('EKSEKUTIF','LOKET-EKS-1','Loket Eksekutif'),
 ('FARMASI','LOKET-FAR-1','Loket Farmasi 1'),('FARMASI','LOKET-FAR-2','Loket Farmasi 2'),
 ('KASIR','LOKET-KSR-1','Kasir 1'),('KASIR','LOKET-KSR-2','Kasir 2')
) AS v(cluster_code, code, name) JOIN queue_clusters c ON c.code = v.cluster_code;

-- ------------------------- Shift & cuti -------------------------
INSERT INTO shift_patterns (code, name, shift_type, start_time, end_time, is_overnight, work_hours) VALUES
 ('PAGI',  'Shift Pagi',        'PAGI',      '07:00','14:00',FALSE,7),
 ('SIANG', 'Shift Siang',       'SIANG',     '14:00','21:00',FALSE,7),
 ('MALAM', 'Shift Malam',       'MALAM',     '21:00','07:00',TRUE, 10),
 ('LONG',  'Long Shift 12 Jam', 'LONG_SHIFT','07:00','19:00',FALSE,12),
 ('LONGM', 'Long Shift Malam',  'LONG_SHIFT','19:00','07:00',TRUE, 12),
 ('ONCALL','On-Call 24 Jam',    'ON_CALL',   '00:00','23:59',FALSE,24),
 ('NS',    'Non-Shift (Kantor)','NON_SHIFT', '08:00','16:00',FALSE,8),
 ('OFF',   'Libur',             'OFF',       '00:00','00:00',FALSE,0);

INSERT INTO leave_types (code, name, annual_quota, is_paid, requires_document) VALUES
 ('TAHUNAN','Cuti Tahunan',12,TRUE,FALSE),('SAKIT','Cuti Sakit',NULL,TRUE,TRUE),('MELAHIRKAN','Cuti Melahirkan',90,TRUE,TRUE),
 ('BESAR','Cuti Besar',NULL,TRUE,FALSE),('PENTING','Cuti Alasan Penting',NULL,TRUE,FALSE),('IZIN','Izin Tanpa Gaji',NULL,FALSE,FALSE),
 ('TUGAS_BELAJAR','Tugas Belajar',NULL,TRUE,TRUE),('SEMINAR','Seminar/Pelatihan',NULL,TRUE,TRUE);

-- ------------------------- Penjamin -------------------------
INSERT INTO payers (code, name, payer_type, payment_term_days) VALUES
 ('UMUM','Pasien Umum (Bayar Sendiri)','UMUM',0),
 ('BPJS','BPJS Kesehatan','BPJS',30),
 ('PEGAWAI','Pegawai dan Keluarga RS','PEGAWAI',0),
 ('CSR','Dana CSR / Subsidi Pasien Tidak Mampu','CSR',30),
 ('JASARAHARJA','PT Jasa Raharja','PEMERINTAH',30);

-- ------------------------- Kelompok tarif -> akun pendapatan -------------------------
INSERT INTO tariff_groups (code, name, category, revenue_coa_id)
SELECT v.code, v.name, v.cat, a.id
FROM (VALUES
 ('KONSUL',  'Konsultasi Dokter Spesialis/Subspesialis','KONSULTASI','4.1.01'),
 ('VISITE',  'Visite Dokter',                           'VISITE','4.1.02'),
 ('TIND-POLI','Tindakan Poli (Kulit/THT/Gigi/Mata/Bedah)','TINDAKAN_POLI','4.1.01'),
 ('OP-KECIL','Operasi Kecil',                           'OPERASI_KECIL','4.1.04'),
 ('OP-SEDANG','Operasi Sedang',                         'OPERASI_SEDANG','4.1.04'),
 ('OP-BESAR','Operasi Besar',                           'OPERASI_BESAR','4.1.04'),
 ('OP-KHUSUS','Operasi Khusus',                         'OPERASI_KHUSUS','4.1.04'),
 ('LAB',     'Laboratorium',                            'LABORATORIUM','4.1.05'),
 ('RAD',     'Radiologi',                               'RADIOLOGI','4.1.06'),
 ('KAMAR',   'Akomodasi Kamar Rawat Inap',              'KAMAR','4.1.02'),
 ('IGD',     'Tindakan dan Layanan IGD',                'IGD','4.1.03'),
 ('PENUNJANG','Penunjang Medis (Cath Lab, Endoskopi, Radioterapi)','PENUNJANG','4.1.07'),
 ('HD',      'Hemodialisis',                            'HEMODIALISIS','4.1.07'),
 ('REHAB',   'Rehabilitasi Medik',                      'REHAB_MEDIK','4.1.08'),
 ('AMBULANS','Ambulans',                                'AMBULANS','4.1.11'),
 ('ADMIN',   'Administrasi, Materai dan Lain-lain',     'ADMINISTRASI','4.1.13')
) AS v(code, name, cat, coa) JOIN coa_accounts a ON a.code = v.coa;

-- Skema tarif default pasien umum (harga diisi lewat modul Master Tarif)
INSERT INTO tariff_schedules (code, name, payer_type, effective_from, is_default, decree_no)
VALUES ('TARIF-UMUM-2026','Tarif Umum Tahun 2026','UMUM','2026-01-01',TRUE,'SK Direktur (isi nomor SK)');

-- ------------------------- Farmasi & gudang -------------------------
INSERT INTO pharmacy_depots (code, name, depot_type, unit_id, is_main_warehouse)
SELECT v.code, v.name, v.dtype, u.id, v.main
FROM (VALUES
 ('GF',   'Gudang Farmasi Utama',        'GUDANG_FARMASI','U-FARM',TRUE),
 ('DRJ',  'Depo Rawat Jalan',            'RAWAT_JALAN','U-FARM',FALSE),
 ('DRI',  'Depo Rawat Inap',             'RAWAT_INAP','U-FARM',FALSE),
 ('DIGD', 'Depo IGD',                    'IGD','U-FARM',FALSE),
 ('DOK',  'Depo Kamar Operasi',          'KAMAR_OPERASI','U-FARM',FALSE),
 ('DICU', 'Depo ICU',                    'ICU','U-FARM',FALSE),
 ('DKEMO','Depo Kemoterapi',             'KEMOTERAPI','U-FARM',FALSE),
 ('DSTER','Unit Pencampuran Steril (IV Admixture)','STERIL','U-FARM',FALSE),
 ('DPROD','Unit Produksi Farmasi',       'PRODUKSI','U-FARM',FALSE),
 ('DNARK','Lemari Narkotika/Psikotropika','NARKOTIKA','U-FARM',FALSE),
 ('DKARA','Area Karantina/Kedaluwarsa',  'KARANTINA','U-FARM',FALSE)
) AS v(code, name, dtype, unit_code, main) JOIN units u ON u.code = v.unit_code;

INSERT INTO warehouses (code, name, unit_id)
SELECT v.code, v.name, u.id FROM (VALUES
 ('GU','Gudang Umum','U-LOG'),('GATK','Gudang ATK dan Cetakan','U-LOG'),('GTEK','Gudang Teknik dan Sparepart','U-IPSRS'),
 ('GLIN','Gudang Linen','U-LAUN'),('GKIT','Gudang Dapur Gizi dan Kantin','U-GIZI')
) AS v(code, name, unit_code) JOIN units u ON u.code = v.unit_code;

-- ------------------------- Gizi, parkir, mutu -------------------------
INSERT INTO diet_types (code, name, description, kcal_target) VALUES
 ('BIASA','Makanan Biasa','Tanpa pantangan khusus',2100),
 ('DM','Diet Diabetes Melitus','Rendah gula sederhana, karbohidrat kompleks',1700),
 ('DJ','Diet Jantung','Rendah lemak jenuh, rendah garam',1800),
 ('RG','Diet Rendah Garam','Natrium dibatasi',2000),
 ('GINJAL','Diet Penyakit Ginjal','Protein, kalium, fosfor dibatasi',1800),
 ('HATI','Diet Penyakit Hati','Tinggi kalori, protein sesuai toleransi',2200),
 ('RP','Diet Rendah Protein','Protein dibatasi',1800),
 ('TKTP','Diet Tinggi Kalori Tinggi Protein','Untuk malnutrisi/pasca operasi',2600),
 ('LAMBUNG','Diet Lambung','Porsi kecil sering, tanpa iritan',1900),
 ('ENTERAL','Nutrisi Enteral (NGT)','Formula enteral',NULL),
 ('PUASA','Puasa','Tidak diberikan makanan',NULL);

INSERT INTO parking_areas (code, name, capacity_car, capacity_motor) VALUES
 ('P-UTAMA','Parkir Utama',200,500),('P-IGD','Parkir IGD',20,50),('P-VIP','Parkir Paviliun/VIP',30,20);
INSERT INTO parking_tariffs (vehicle_type, first_hour, next_hour, daily_max, lost_ticket_fee, effective_from) VALUES
 ('MOTOR',2000,1000,8000,25000,'2026-01-01'),('MOBIL',5000,2000,25000,50000,'2026-01-01'),
 ('BUS',10000,5000,50000,100000,'2026-01-01'),('SEPEDA',1000,0,1000,0,'2026-01-01');

-- 13 Indikator Nasional Mutu (INM) rumah sakit
INSERT INTO quality_indicators (code, name, category, numerator_def, denominator_def, target_value, target_operator) VALUES
 ('INM-01','Kepatuhan Kebersihan Tangan','INM','Jumlah kesempatan kebersihan tangan yang dilakukan petugas','Jumlah kesempatan kebersihan tangan yang diobservasi',85,'>='),
 ('INM-02','Kepatuhan Penggunaan Alat Pelindung Diri (APD)','INM','Jumlah petugas yang patuh menggunakan APD sesuai indikasi','Jumlah petugas yang diobservasi',100,'>='),
 ('INM-03','Kepatuhan Identifikasi Pasien','INM','Jumlah pasien yang diidentifikasi dengan benar','Jumlah pasien yang diobservasi',100,'>='),
 ('INM-04','Waktu Tanggap Operasi Seksio Sesarea Emergensi','INM','Pasien SC emergensi kategori 1 yang dioperasi <= 30 menit sejak keputusan','Seluruh pasien SC emergensi kategori 1',80,'>='),
 ('INM-05','Waktu Tunggu Rawat Jalan','INM','Pasien rawat jalan dengan waktu tunggu <= 60 menit','Seluruh pasien rawat jalan yang disurvei',80,'>='),
 ('INM-06','Penundaan Operasi Elektif','INM','Pasien operasi elektif yang tertunda > 1 jam dari jadwal','Seluruh pasien operasi elektif',5,'<='),
 ('INM-07','Kepatuhan Waktu Visite Dokter','INM','Visite DPJP yang dilakukan pukul 06.00-14.00','Seluruh visite DPJP yang diobservasi',80,'>='),
 ('INM-08','Pelaporan Hasil Kritis Laboratorium','INM','Hasil kritis yang dilaporkan <= 30 menit ke DPJP','Seluruh hasil kritis laboratorium',100,'>='),
 ('INM-09','Kepatuhan Penggunaan Formularium Nasional','INM','Item obat yang diresepkan sesuai Fornas','Seluruh item obat yang diresepkan',80,'>='),
 ('INM-10','Kepatuhan Terhadap Alur Klinis (Clinical Pathway)','INM','Pasien yang dirawat sesuai clinical pathway','Seluruh pasien dengan diagnosis ber-clinical pathway',80,'>='),
 ('INM-11','Kepatuhan Upaya Pencegahan Risiko Pasien Jatuh','INM','Pasien berisiko jatuh dengan upaya pencegahan lengkap','Seluruh pasien berisiko jatuh',100,'>='),
 ('INM-12','Kecepatan Waktu Tanggap Komplain','INM','Komplain yang ditanggapi sesuai grading waktu','Seluruh komplain',80,'>='),
 ('INM-13','Kepuasan Pasien dan Keluarga','INM','Pasien/keluarga yang menyatakan puas','Seluruh responden survei',76.61,'>=');

-- ------------------------- Template notifikasi -------------------------
INSERT INTO notification_templates (code, channel, subject, body, variables) VALUES
 ('PENGINGAT_KONTROL','WHATSAPP',NULL,'Yth. {{nama_pasien}}, kami mengingatkan jadwal kontrol Anda di {{poli}} dengan {{dokter}} pada {{tanggal}}. Mohon hadir 30 menit sebelumnya. Terima kasih.','["nama_pasien","poli","dokter","tanggal"]'),
 ('KONFIRMASI_BOOKING','WHATSAPP',NULL,'Booking berhasil. Kode: {{kode_booking}}. {{poli}} - {{dokter}}, {{tanggal}} estimasi {{jam}}. No. antrean {{no_antrean}}.','["kode_booking","poli","dokter","tanggal","jam","no_antrean"]'),
 ('HASIL_LAB_SIAP','WHATSAPP',NULL,'Hasil pemeriksaan laboratorium {{nama_pasien}} sudah tersedia. Silakan akses melalui portal pasien atau loket.','["nama_pasien"]'),
 ('TAGIHAN_TENANT','EMAIL','Tagihan Sewa {{periode}}','Yth. {{nama_tenant}}, terlampir tagihan sewa dan utilitas periode {{periode}} sebesar {{total}}, jatuh tempo {{jatuh_tempo}}.','["nama_tenant","periode","total","jatuh_tempo"]'),
 ('KREDENSIAL_KEDALUWARSA','EMAIL','Peringatan Masa Berlaku {{jenis}}','Dokumen {{jenis}} atas nama {{nama_pegawai}} akan berakhir pada {{tanggal}}. Mohon segera diperpanjang agar jadwal praktik tidak diblokir.','["jenis","nama_pegawai","tanggal"]'),
 ('PLAFON_GL_HAMPIR_HABIS','EMAIL','Plafon Guarantee Letter {{no_gl}}','Penggunaan plafon GL {{no_gl}} pasien {{nama_pasien}} telah mencapai {{persen}}%.','["no_gl","nama_pasien","persen"]'),
 ('SLIP_GAJI','EMAIL','Slip Gaji {{periode}}','Slip gaji periode {{periode}} tersedia pada portal pegawai.','["periode"]');

-- ------------------------- PPh 21 -------------------------
-- PTKP (PMK 101/PMK.010/2016): WP 54 jt + kawin 4,5 jt + 4,5 jt per tanggungan (maks. 3)
INSERT INTO ptkp_values (ptkp_status, annual_amount, ter_category, effective_from) VALUES
 ('TK/0',54000000,'A','2016-01-01'),('TK/1',58500000,'A','2016-01-01'),('TK/2',63000000,'B','2016-01-01'),('TK/3',67500000,'B','2016-01-01'),
 ('K/0', 58500000,'A','2016-01-01'),('K/1', 63000000,'B','2016-01-01'),('K/2', 67500000,'B','2016-01-01'),('K/3', 72000000,'C','2016-01-01');

-- Tarif Pasal 17 UU HPP
INSERT INTO pph21_progressive_brackets (bracket_no, income_from, income_to, rate_pct, effective_from) VALUES
 (1,0,60000000,5,'2022-01-01'),(2,60000000,250000000,15,'2022-01-01'),(3,250000000,500000000,25,'2022-01-01'),
 (4,500000000,5000000000,30,'2022-01-01'),(5,5000000000,NULL,35,'2022-01-01');

-- Tarif Efektif Rata-rata bulanan (PP 58/2023 Lampiran A-C). income_to inklusif.
-- WAJIB diverifikasi kembali dengan lampiran resmi PP 58/2023 sebelum payroll produksi.
INSERT INTO pph21_ter_rates (ter_category, income_from, income_to, rate_pct, effective_from)
SELECT 'A', lag_to, income_to, rate, '2024-01-01'
FROM (
  SELECT COALESCE(LAG(income_to) OVER (ORDER BY income_to NULLS LAST) + 1, 0) AS lag_to, income_to, rate
  FROM (VALUES
   (5400000,0.00),(5650000,0.25),(5950000,0.50),(6300000,0.75),(6750000,1.00),(7500000,1.25),(8550000,1.50),(9650000,1.75),
   (10050000,2.00),(10350000,2.25),(10700000,2.50),(11050000,3.00),(11600000,3.50),(12500000,4.00),(13750000,5.00),(15100000,6.00),
   (16950000,7.00),(19750000,8.00),(24150000,9.00),(26450000,10.00),(28000000,11.00),(30050000,12.00),(32400000,13.00),(35400000,14.00),
   (39100000,15.00),(43850000,16.00),(47800000,17.00),(51400000,18.00),(56300000,19.00),(62200000,20.00),(68600000,21.00),(77500000,22.00),
   (89000000,23.00),(103000000,24.00),(125000000,25.00),(157000000,26.00),(206000000,27.00),(337000000,28.00),(454000000,29.00),
   (550000000,30.00),(695000000,31.00),(910000000,32.00),(1400000000,33.00),(NULL,34.00)
  ) AS t(income_to, rate)
) x;

INSERT INTO pph21_ter_rates (ter_category, income_from, income_to, rate_pct, effective_from)
SELECT 'B', lag_to, income_to, rate, '2024-01-01'
FROM (
  SELECT COALESCE(LAG(income_to) OVER (ORDER BY income_to NULLS LAST) + 1, 0) AS lag_to, income_to, rate
  FROM (VALUES
   (6200000,0.00),(6500000,0.25),(6850000,0.50),(7300000,0.75),(9200000,1.00),(10750000,1.50),(11250000,2.00),(11600000,2.50),
   (12600000,3.00),(13600000,4.00),(14950000,5.00),(16400000,6.00),(18450000,7.00),(21850000,8.00),(26000000,9.00),(27700000,10.00),
   (29350000,11.00),(31450000,12.00),(33950000,13.00),(37100000,14.00),(41100000,15.00),(45800000,16.00),(49500000,17.00),(53800000,18.00),
   (58500000,19.00),(64000000,20.00),(71000000,21.00),(80000000,22.00),(93000000,23.00),(109000000,24.00),(129000000,25.00),(163000000,26.00),
   (211000000,27.00),(374000000,28.00),(459000000,29.00),(555000000,30.00),(704000000,31.00),(957000000,32.00),(1405000000,33.00),(NULL,34.00)
  ) AS t(income_to, rate)
) x;

INSERT INTO pph21_ter_rates (ter_category, income_from, income_to, rate_pct, effective_from)
SELECT 'C', lag_to, income_to, rate, '2024-01-01'
FROM (
  SELECT COALESCE(LAG(income_to) OVER (ORDER BY income_to NULLS LAST) + 1, 0) AS lag_to, income_to, rate
  FROM (VALUES
   (6600000,0.00),(6950000,0.25),(7350000,0.50),(7800000,0.75),(8850000,1.00),(9800000,1.25),(10950000,1.50),(11200000,1.75),
   (12050000,2.00),(12950000,3.00),(14150000,4.00),(15550000,5.00),(17050000,6.00),(19500000,7.00),(22700000,8.00),(26600000,9.00),
   (28100000,10.00),(30100000,11.00),(32600000,12.00),(35400000,13.00),(38900000,14.00),(43000000,15.00),(47400000,16.00),(51200000,17.00),
   (55800000,18.00),(60400000,19.00),(66700000,20.00),(74500000,21.00),(83200000,22.00),(95600000,23.00),(110000000,24.00),(134000000,25.00),
   (169000000,26.00),(221000000,27.00),(390000000,28.00),(463000000,29.00),(561000000,30.00),(709000000,31.00),(965000000,32.00),(1419000000,33.00),(NULL,34.00)
  ) AS t(income_to, rate)
) x;

-- ------------------------- Komponen payroll & remunerasi -------------------------
INSERT INTO payroll_components (code, name, component_type, is_taxable, is_fixed, default_rate_pct, max_base_amount, expense_coa_id, liability_coa_id)
SELECT v.code, v.name, v.ctype, v.taxable, v.fixed, v.rate, v.maxbase, e.id, l.id
FROM (VALUES
 ('GAJI_POKOK','Gaji Pokok','PENDAPATAN',TRUE,TRUE,NULL::numeric,NULL::numeric,'5.3.01',NULL),
 ('TUNJ_JABATAN','Tunjangan Jabatan','PENDAPATAN',TRUE,TRUE,NULL,NULL,'5.3.02',NULL),
 ('TUNJ_FUNGSIONAL','Tunjangan Fungsional','PENDAPATAN',TRUE,TRUE,NULL,NULL,'5.3.02',NULL),
 ('TUNJ_KELUARGA','Tunjangan Keluarga','PENDAPATAN',TRUE,TRUE,NULL,NULL,'5.3.02',NULL),
 ('UANG_MAKAN','Uang Makan','PENDAPATAN',TRUE,FALSE,NULL,NULL,'5.3.04',NULL),
 ('UANG_JAGA','Uang Jaga','PENDAPATAN',TRUE,FALSE,NULL,NULL,'5.2.05',NULL),
 ('LEMBUR','Upah Lembur','PENDAPATAN',TRUE,FALSE,NULL,NULL,'5.2.05',NULL),
 ('JASA_MEDIS','Jasa Medis / Fee for Service','PENDAPATAN',TRUE,FALSE,NULL,NULL,'5.2.01','2.1.01.04'),
 ('REMUNERASI','Jasa Pelayanan Non-Dokter','PENDAPATAN',TRUE,FALSE,NULL,NULL,'5.2.04','2.1.01.05'),
 ('THR','Tunjangan Hari Raya','PENDAPATAN',TRUE,FALSE,NULL,NULL,'5.3.06',NULL),
 ('BPJS_KES_PK','BPJS Kesehatan Pemberi Kerja (4%)','TUNJANGAN_PAJAK',TRUE,TRUE,4.0,12000000,'5.3.03','2.1.04.01'),
 ('BPJS_JKK','JKK Pemberi Kerja','TUNJANGAN_PAJAK',TRUE,TRUE,0.24,NULL,'5.3.03','2.1.04.02'),
 ('BPJS_JKM','JKM Pemberi Kerja (0,3%)','TUNJANGAN_PAJAK',TRUE,TRUE,0.30,NULL,'5.3.03','2.1.04.02'),
 ('BPJS_KES_PEG','BPJS Kesehatan Pegawai (1%)','POTONGAN',FALSE,TRUE,1.0,12000000,NULL,'2.1.04.01'),
 ('BPJS_JHT_PEG','JHT Pegawai (2%)','POTONGAN',FALSE,TRUE,2.0,NULL,NULL,'2.1.04.02'),
 ('BPJS_JP_PEG','Jaminan Pensiun Pegawai (1%)','POTONGAN',FALSE,TRUE,1.0,NULL,NULL,'2.1.04.02'),
 ('PPH21','PPh Pasal 21','POTONGAN',FALSE,FALSE,NULL,NULL,NULL,'2.1.03.02'),
 ('POT_KOPERASI','Potongan Koperasi','POTONGAN',FALSE,FALSE,NULL,NULL,NULL,'2.1.04.03'),
 ('POT_KANTIN','Potongan Kantin','POTONGAN',FALSE,FALSE,NULL,NULL,NULL,'2.1.04.03')
) AS v(code, name, ctype, taxable, fixed, rate, maxbase, exp_code, liab_code)
LEFT JOIN coa_accounts e ON e.code = v.exp_code
LEFT JOIN coa_accounts l ON l.code = v.liab_code;

INSERT INTO remun_indices (category, code, name, points) VALUES
 ('JABATAN','J-KABID','Kepala Bidang / Instalasi',100),('JABATAN','J-KARU','Kepala Ruangan / Koordinator',70),('JABATAN','J-PELAKSANA','Pelaksana',40),
 ('JABATAN','J-APOTEKER','Apoteker',60),('JABATAN','J-PERAWAT-PK','Perawat Primer (PK II-IV)',55),('JABATAN','J-PERAWAT','Perawat Pelaksana',45),
 ('RISIKO','R-TINGGI','Risiko Tinggi (ICU, IGD, OK, Isolasi)',30),('RISIKO','R-SEDANG','Risiko Sedang (Rawat Inap, Lab, Radiologi)',20),('RISIKO','R-RENDAH','Risiko Rendah',10),
 ('KEGAWATAN','K-ONCALL','Kesiapsiagaan On-Call',10),
 ('PENDIDIKAN','P-S2','Pendidikan S2/Profesi Ners Spesialis',15),('PENDIDIKAN','P-S1','Pendidikan S1/Profesi',10),('PENDIDIKAN','P-D3','Pendidikan D3',5),
 ('MASA_KERJA','M-5','Masa Kerja 0-5 tahun',5),('MASA_KERJA','M-10','Masa Kerja 6-10 tahun',10),('MASA_KERJA','M-15','Masa Kerja > 10 tahun',15);

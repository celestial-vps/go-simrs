-- =============================================================================
-- 000017 : Seed RBAC (role, permission granular, role-permission), menu sidebar, user admin awal
-- Format permission: <modul>.<aksi>
-- User awal: username 'superadmin' / password 'Admin@12345' (WAJIB diganti saat login pertama)
-- =============================================================================

INSERT INTO roles (code, name, description, is_system) VALUES
 ('SUPERADMIN',      'Super Administrator',        'Akses penuh seluruh sistem',                              TRUE),
 ('ADMIN_SISTEM',    'Administrator Sistem',       'Manajemen user, role, master, dan konfigurasi',           TRUE),
 ('DIREKTUR',        'Direksi / Manajemen',        'Monitoring eksekutif, persetujuan berjenjang',            TRUE),
 ('DOKTER',          'Dokter',                     'DPJP, dokter jaga, konsulen',                             TRUE),
 ('PERAWAT',         'Perawat',                    'Perawat poli, rawat inap, IGD, ICU',                      TRUE),
 ('BIDAN',           'Bidan',                      'Bidan VK dan KIA',                                        TRUE),
 ('ADMISI',          'Petugas Pendaftaran/Admisi', 'Registrasi, antrean, ADT',                                TRUE),
 ('KASIR',           'Kasir',                      'Penerimaan pembayaran pasien',                            TRUE),
 ('APOTEKER',        'Apoteker',                   'Farmasi klinis, verifikasi resep, peracikan',             TRUE),
 ('ASISTEN_APOTEKER','Tenaga Teknis Kefarmasian',  'Penyiapan dan penyerahan obat',                           TRUE),
 ('GUDANG_FARMASI',  'Petugas Gudang Farmasi',     'Pengadaan, penerimaan batch/ED, mutasi stok',             TRUE),
 ('ANALIS_LAB',      'Analis Laboratorium',        'LIS, pemeriksaan, validasi hasil',                        TRUE),
 ('RADIOGRAFER',     'Radiografer',                'RIS/PACS, pemeriksaan radiologi',                         TRUE),
 ('CODER',           'Koder & Verifikator Klaim',  'Koding ICD, grouping, klaim BPJS/asuransi',               TRUE),
 ('KEUANGAN',        'Staf Keuangan',              'AR/AP, kas bank, anggaran, pajak',                        TRUE),
 ('AKUNTAN',         'Akuntan',                    'Jurnal, buku besar, laporan keuangan, closing',           TRUE),
 ('HRD',             'HRD & Kepegawaian',          'SDM, kredensial, shift, payroll',                         TRUE),
 ('LOGISTIK',        'Logistik & Aset',            'Gudang umum, PR/PO, aset, IPSRS',                         TRUE),
 ('GIZI',            'Instalasi Gizi',             'Diet pasien, jatah makan, dapur',                         TRUE),
 ('MUTU',            'Mutu, PPI & K3RS',           'PMKP, IKP, HAIs, K3',                                     TRUE),
 ('CUSTOMER_CARE',   'Customer Care',              'Keluhan, survei IKM, pengingat kontrol',                  TRUE),
 ('KASIR_KANTIN',    'Kasir Kantin',               'POS kantin / kafetaria',                                  TRUE),
 ('PETUGAS_PARKIR',  'Petugas Parkir',             'Tiket dan setoran parkir',                                TRUE),
 ('IT_SUPPORT',      'IT Support',                 'Helpdesk, integrasi, monitoring',                         TRUE);

-- ---------------------------------------------------------------------------
-- Permission: modul x aksi standar
-- ---------------------------------------------------------------------------
INSERT INTO permissions (code, module, action, description)
SELECT m.module || '.' || a.action, m.module, a.action,
       initcap(replace(m.module, '_', ' ')) || ' - ' || a.action
FROM (VALUES
 ('dashboard'),('executive_dashboard'),('user'),('role'),('audit_log'),('setting'),('menu'),
 ('pasien'),('booking'),('antrean'),('registrasi'),('adt'),('bed'),('customer_care'),
 ('poli'),('jadwal_dokter'),('rme'),('asesmen'),('cppt'),('igd'),('rawat_inap'),('icu'),('konsul'),('surat_kontrol'),('informed_consent'),('resume_medis'),
 ('ok'),('anestesi'),('vk'),('cathlab'),('endoskopi'),('hemodialisis'),('radioterapi'),('rehab_medik'),
 ('lab'),('bank_darah'),('radiologi'),
 ('farmasi_master'),('farmasi_stok'),('farmasi_pengadaan'),('farmasi_resep'),('farmasi_dispensing'),('farmasi_racik'),('farmasi_steril'),('kemoterapi'),('farmasi_produksi'),
 ('tarif'),('billing'),('kasir'),('deposit'),('refund'),
 ('bpjs'),('eklaim'),('klaim'),('asuransi'),('csr'),
 ('gizi'),('kantin'),('parkir'),('tenant'),
 ('gudang'),('procurement'),('vendor'),('aset'),('ipsrs'),('cssd'),('laundry'),('k3'),
 ('mutu'),('ppi'),('forensik'),('pendidikan'),('ambulans'),('eoffice'),('sop'),('helpdesk'),
 ('coa'),('cost_center'),('jurnal'),('kas_bank'),('piutang'),('hutang'),('anggaran'),('unit_cost'),('pajak'),('laporan_keuangan'),('periode_fiskal'),
 ('pegawai'),('kredensial'),('shift'),('presensi'),('cuti'),('lembur'),('gaji_dokter'),('jasa_medis'),('remunerasi'),('payroll'),
 ('integrasi'),('satusehat'),('sirs'),('sisrute'),('notifikasi'),('report_builder'),('tte'),('master_data')
) AS m(module)
CROSS JOIN (VALUES ('view'),('create'),('update'),('delete'),('approve'),('export')) AS a(action);

-- Permission aksi khusus
INSERT INTO permissions (code, module, action, description) VALUES
 ('pasien.merge',           'pasien',     'merge',     'Merge No. RM duplikat'),
 ('pasien.print_wristband', 'pasien',     'print',     'Cetak gelang barcode/RFID'),
 ('antrean.call',           'antrean',    'call',      'Memanggil antrean'),
 ('igd.triage',             'igd',        'triage',    'Melakukan triase'),
 ('igd.activate_code',      'igd',        'activate',  'Aktivasi Code Blue/Stroke/STEMI'),
 ('farmasi_resep.verify',   'farmasi_resep',     'verify',   'Verifikasi resep oleh apoteker'),
 ('farmasi_stok.opname',    'farmasi_stok',      'opname',   'Stok opname farmasi'),
 ('farmasi_stok.destroy',   'farmasi_stok',      'destroy',  'Pemusnahan obat kedaluwarsa'),
 ('farmasi_pengadaan.sp_narkotika','farmasi_pengadaan','sp_narkotika','SP Narkotika/Psikotropika/Prekursor'),
 ('kasir.open_shift',       'kasir',      'open_shift','Buka shift kasir'),
 ('kasir.close_shift',      'kasir',      'close_shift','Tutup shift kasir'),
 ('kasir.cancel_payment',   'kasir',      'cancel',    'Pembatalan pembayaran'),
 ('klaim.submit',           'klaim',      'submit',    'Kirim klaim ke BPJS/asuransi'),
 ('klaim.grouping',         'klaim',      'grouping',  'Grouping INA-CBGs / iDRG'),
 ('jurnal.post',            'jurnal',     'post',      'Posting jurnal'),
 ('jurnal.reverse',         'jurnal',     'reverse',   'Pembalikan jurnal'),
 ('periode_fiskal.close',   'periode_fiskal','close',  'Tutup periode fiskal'),
 ('payroll.calculate',      'payroll',    'calculate', 'Hitung payroll'),
 ('payroll.pay',            'payroll',    'pay',       'Generate file transfer bank'),
 ('jasa_medis.release',     'jasa_medis', 'release',   'Rilis jasa medis dokter'),
 ('integrasi.retry',        'integrasi',  'retry',     'Retry pengiriman integrasi'),
 ('rme.sign',               'rme',        'sign',      'Tanda tangan elektronik RME'),
 ('rme.view_sensitive',     'rme',        'view_sensitive','Lihat rekam medis sensitif (HIV, jiwa)');

-- ---------------------------------------------------------------------------
-- Role-permission
-- ---------------------------------------------------------------------------
-- SUPERADMIN: semua permission
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.code = 'SUPERADMIN';

-- ADMIN_SISTEM
INSERT INTO role_permissions (role_id, permission_id)
SELECT DISTINCT r.id, p.id FROM roles r
JOIN (VALUES ('user.%'),('role.%'),('menu.%'),('audit_log.%'),('setting.%'),('master_data.%'),('integrasi.%'),('satusehat.%'),('notifikasi.%'),('report_builder.%'),('helpdesk.%'),('dashboard.view')) AS v(pat) ON TRUE
JOIN permissions p ON p.code LIKE v.pat
WHERE r.code = 'ADMIN_SISTEM';

-- Pola per role: (role, pola permission LIKE)
INSERT INTO role_permissions (role_id, permission_id)
SELECT DISTINCT r.id, p.id
FROM (VALUES
 -- DIREKTUR: melihat/ekspor semua, menyetujui yang bersifat persetujuan
 ('DIREKTUR','%.view'),('DIREKTUR','%.export'),('DIREKTUR','%.approve'),('DIREKTUR','rme.view_sensitive'),
 -- DOKTER
 ('DOKTER','dashboard.view'),('DOKTER','pasien.view'),('DOKTER','antrean.view'),('DOKTER','antrean.call'),('DOKTER','registrasi.view'),
 ('DOKTER','poli.%'),('DOKTER','jadwal_dokter.view'),('DOKTER','rme.%'),('DOKTER','asesmen.%'),('DOKTER','cppt.%'),('DOKTER','igd.%'),('DOKTER','rawat_inap.%'),('DOKTER','icu.%'),
 ('DOKTER','konsul.%'),('DOKTER','surat_kontrol.%'),('DOKTER','informed_consent.%'),('DOKTER','resume_medis.%'),
 ('DOKTER','ok.%'),('DOKTER','anestesi.%'),('DOKTER','vk.%'),('DOKTER','cathlab.%'),('DOKTER','endoskopi.%'),('DOKTER','hemodialisis.%'),('DOKTER','radioterapi.%'),('DOKTER','rehab_medik.%'),
 ('DOKTER','lab.view'),('DOKTER','lab.create'),('DOKTER','radiologi.view'),('DOKTER','radiologi.create'),('DOKTER','bank_darah.view'),('DOKTER','bank_darah.create'),
 ('DOKTER','farmasi_resep.view'),('DOKTER','farmasi_resep.create'),('DOKTER','farmasi_resep.update'),('DOKTER','kemoterapi.view'),('DOKTER','kemoterapi.create'),
 ('DOKTER','klaim.view'),('DOKTER','jasa_medis.view'),('DOKTER','presensi.view'),('DOKTER','cuti.create'),('DOKTER','cuti.view'),('DOKTER','pendidikan.view'),('DOKTER','pendidikan.approve'),('DOKTER','forensik.%'),('DOKTER','rme.view_sensitive'),
 -- PERAWAT
 ('PERAWAT','dashboard.view'),('PERAWAT','pasien.view'),('PERAWAT','antrean.%'),('PERAWAT','registrasi.view'),('PERAWAT','adt.view'),('PERAWAT','bed.%'),
 ('PERAWAT','poli.view'),('PERAWAT','rme.view'),('PERAWAT','rme.create'),('PERAWAT','rme.update'),('PERAWAT','asesmen.%'),('PERAWAT','cppt.%'),('PERAWAT','igd.view'),('PERAWAT','igd.create'),('PERAWAT','igd.update'),('PERAWAT','igd.triage'),('PERAWAT','igd.activate_code'),
 ('PERAWAT','rawat_inap.%'),('PERAWAT','icu.%'),('PERAWAT','informed_consent.view'),('PERAWAT','informed_consent.create'),
 ('PERAWAT','hemodialisis.view'),('PERAWAT','hemodialisis.create'),('PERAWAT','hemodialisis.update'),('PERAWAT','ok.view'),('PERAWAT','ok.create'),('PERAWAT','ok.update'),('PERAWAT','rehab_medik.view'),
 ('PERAWAT','lab.view'),('PERAWAT','lab.create'),('PERAWAT','radiologi.view'),('PERAWAT','farmasi_resep.view'),('PERAWAT','gizi.view'),('PERAWAT','gizi.create'),
 ('PERAWAT','shift.view'),('PERAWAT','presensi.view'),('PERAWAT','cuti.create'),('PERAWAT','cuti.view'),('PERAWAT','k3.create'),('PERAWAT','mutu.create'),
 -- BIDAN
 ('BIDAN','dashboard.view'),('BIDAN','pasien.view'),('BIDAN','pasien.create'),('BIDAN','pasien.update'),('BIDAN','antrean.%'),('BIDAN','rme.view'),('BIDAN','rme.create'),('BIDAN','rme.update'),
 ('BIDAN','asesmen.%'),('BIDAN','cppt.%'),('BIDAN','vk.%'),('BIDAN','rawat_inap.%'),('BIDAN','informed_consent.%'),('BIDAN','presensi.view'),('BIDAN','cuti.create'),('BIDAN','cuti.view'),
 -- ADMISI
 ('ADMISI','dashboard.view'),('ADMISI','pasien.%'),('ADMISI','booking.%'),('ADMISI','antrean.%'),('ADMISI','registrasi.%'),('ADMISI','adt.%'),('ADMISI','bed.%'),('ADMISI','jadwal_dokter.view'),
 ('ADMISI','poli.view'),('ADMISI','surat_kontrol.view'),('ADMISI','bpjs.view'),('ADMISI','bpjs.create'),('ADMISI','bpjs.update'),('ADMISI','asuransi.view'),('ADMISI','csr.view'),('ADMISI','billing.view'),('ADMISI','deposit.create'),('ADMISI','deposit.view'),
 ('ADMISI','customer_care.view'),('ADMISI','customer_care.create'),('ADMISI','tarif.view'),
 -- KASIR
 ('KASIR','dashboard.view'),('KASIR','pasien.view'),('KASIR','registrasi.view'),('KASIR','antrean.view'),('KASIR','antrean.call'),('KASIR','billing.view'),('KASIR','billing.update'),
 ('KASIR','kasir.view'),('KASIR','kasir.create'),('KASIR','kasir.export'),('KASIR','kasir.open_shift'),('KASIR','kasir.close_shift'),('KASIR','deposit.%'),('KASIR','refund.create'),('KASIR','refund.view'),('KASIR','tarif.view'),('KASIR','asuransi.view'),
 -- APOTEKER
 ('APOTEKER','dashboard.view'),('APOTEKER','pasien.view'),('APOTEKER','registrasi.view'),('APOTEKER','rme.view'),('APOTEKER','antrean.%'),
 ('APOTEKER','farmasi_master.%'),('APOTEKER','farmasi_stok.%'),('APOTEKER','farmasi_pengadaan.%'),('APOTEKER','farmasi_resep.%'),('APOTEKER','farmasi_dispensing.%'),('APOTEKER','farmasi_racik.%'),('APOTEKER','farmasi_steril.%'),('APOTEKER','kemoterapi.%'),('APOTEKER','farmasi_produksi.%'),
 ('APOTEKER','presensi.view'),('APOTEKER','cuti.create'),('APOTEKER','cuti.view'),
 -- ASISTEN_APOTEKER
 ('ASISTEN_APOTEKER','dashboard.view'),('ASISTEN_APOTEKER','pasien.view'),('ASISTEN_APOTEKER','antrean.%'),('ASISTEN_APOTEKER','farmasi_master.view'),('ASISTEN_APOTEKER','farmasi_stok.view'),
 ('ASISTEN_APOTEKER','farmasi_resep.view'),('ASISTEN_APOTEKER','farmasi_dispensing.%'),('ASISTEN_APOTEKER','farmasi_racik.view'),('ASISTEN_APOTEKER','farmasi_racik.create'),
 -- GUDANG_FARMASI
 ('GUDANG_FARMASI','dashboard.view'),('GUDANG_FARMASI','farmasi_master.view'),('GUDANG_FARMASI','farmasi_stok.%'),('GUDANG_FARMASI','farmasi_pengadaan.view'),('GUDANG_FARMASI','farmasi_pengadaan.create'),('GUDANG_FARMASI','farmasi_pengadaan.update'),('GUDANG_FARMASI','vendor.view'),
 -- ANALIS_LAB
 ('ANALIS_LAB','dashboard.view'),('ANALIS_LAB','pasien.view'),('ANALIS_LAB','registrasi.view'),('ANALIS_LAB','lab.%'),('ANALIS_LAB','bank_darah.%'),('ANALIS_LAB','presensi.view'),('ANALIS_LAB','cuti.create'),('ANALIS_LAB','cuti.view'),
 -- RADIOGRAFER
 ('RADIOGRAFER','dashboard.view'),('RADIOGRAFER','pasien.view'),('RADIOGRAFER','registrasi.view'),('RADIOGRAFER','radiologi.%'),('RADIOGRAFER','presensi.view'),('RADIOGRAFER','cuti.create'),('RADIOGRAFER','cuti.view'),
 -- CODER
 ('CODER','dashboard.view'),('CODER','pasien.view'),('CODER','registrasi.view'),('CODER','rme.view'),('CODER','resume_medis.view'),('CODER','billing.view'),('CODER','bpjs.%'),('CODER','eklaim.%'),('CODER','klaim.%'),('CODER','asuransi.%'),('CODER','csr.view'),('CODER','surat_kontrol.view'),
 -- KEUANGAN
 ('KEUANGAN','dashboard.view'),('KEUANGAN','executive_dashboard.view'),('KEUANGAN','billing.view'),('KEUANGAN','kasir.view'),('KEUANGAN','kasir.export'),('KEUANGAN','kasir.cancel_payment'),('KEUANGAN','refund.%'),
 ('KEUANGAN','piutang.%'),('KEUANGAN','hutang.%'),('KEUANGAN','kas_bank.%'),('KEUANGAN','anggaran.%'),('KEUANGAN','pajak.%'),('KEUANGAN','klaim.view'),('KEUANGAN','asuransi.%'),('KEUANGAN','csr.%'),('KEUANGAN','tenant.%'),('KEUANGAN','parkir.%'),('KEUANGAN','kantin.view'),('KEUANGAN','vendor.%'),
 ('KEUANGAN','procurement.view'),('KEUANGAN','coa.view'),('KEUANGAN','jurnal.view'),('KEUANGAN','laporan_keuangan.view'),('KEUANGAN','laporan_keuangan.export'),('KEUANGAN','payroll.view'),('KEUANGAN','payroll.pay'),
 -- AKUNTAN
 ('AKUNTAN','dashboard.view'),('AKUNTAN','executive_dashboard.view'),('AKUNTAN','coa.%'),('AKUNTAN','cost_center.%'),('AKUNTAN','jurnal.%'),('AKUNTAN','kas_bank.%'),('AKUNTAN','piutang.view'),('AKUNTAN','hutang.view'),
 ('AKUNTAN','anggaran.%'),('AKUNTAN','unit_cost.%'),('AKUNTAN','pajak.%'),('AKUNTAN','laporan_keuangan.%'),('AKUNTAN','periode_fiskal.%'),('AKUNTAN','aset.view'),('AKUNTAN','payroll.view'),('AKUNTAN','tarif.view'),('AKUNTAN','billing.view'),
 -- HRD
 ('HRD','dashboard.view'),('HRD','pegawai.%'),('HRD','kredensial.%'),('HRD','shift.%'),('HRD','presensi.%'),('HRD','cuti.%'),('HRD','lembur.%'),('HRD','jadwal_dokter.%'),
 ('HRD','gaji_dokter.%'),('HRD','jasa_medis.%'),('HRD','remunerasi.%'),('HRD','payroll.%'),('HRD','pendidikan.%'),('HRD','master_data.view'),
 -- LOGISTIK
 ('LOGISTIK','dashboard.view'),('LOGISTIK','gudang.%'),('LOGISTIK','procurement.%'),('LOGISTIK','vendor.%'),('LOGISTIK','aset.%'),('LOGISTIK','ipsrs.%'),('LOGISTIK','cssd.%'),('LOGISTIK','laundry.%'),('LOGISTIK','ambulans.%'),('LOGISTIK','sop.view'),('LOGISTIK','eoffice.%'),
 -- GIZI
 ('GIZI','dashboard.view'),('GIZI','pasien.view'),('GIZI','registrasi.view'),('GIZI','rawat_inap.view'),('GIZI','gizi.%'),('GIZI','kantin.%'),('GIZI','gudang.view'),('GIZI','presensi.view'),('GIZI','cuti.create'),('GIZI','cuti.view'),
 -- MUTU
 ('MUTU','dashboard.view'),('MUTU','executive_dashboard.view'),('MUTU','mutu.%'),('MUTU','ppi.%'),('MUTU','k3.%'),('MUTU','sop.%'),('MUTU','pasien.view'),('MUTU','rme.view'),('MUTU','customer_care.view'),('MUTU','laundry.view'),('MUTU','sirs.%'),('MUTU','forensik.view'),
 -- CUSTOMER_CARE
 ('CUSTOMER_CARE','dashboard.view'),('CUSTOMER_CARE','pasien.view'),('CUSTOMER_CARE','customer_care.%'),('CUSTOMER_CARE','booking.%'),('CUSTOMER_CARE','notifikasi.view'),('CUSTOMER_CARE','notifikasi.create'),('CUSTOMER_CARE','antrean.view'),
 -- KASIR_KANTIN
 ('KASIR_KANTIN','dashboard.view'),('KASIR_KANTIN','kantin.view'),('KASIR_KANTIN','kantin.create'),('KASIR_KANTIN','kantin.update'),('KASIR_KANTIN','kasir.open_shift'),('KASIR_KANTIN','kasir.close_shift'),
 -- PETUGAS_PARKIR
 ('PETUGAS_PARKIR','dashboard.view'),('PETUGAS_PARKIR','parkir.view'),('PETUGAS_PARKIR','parkir.create'),('PETUGAS_PARKIR','parkir.update'),('PETUGAS_PARKIR','kasir.open_shift'),('PETUGAS_PARKIR','kasir.close_shift'),
 -- IT_SUPPORT
 ('IT_SUPPORT','dashboard.view'),('IT_SUPPORT','helpdesk.%'),('IT_SUPPORT','integrasi.%'),('IT_SUPPORT','satusehat.%'),('IT_SUPPORT','audit_log.view'),('IT_SUPPORT','user.view'),('IT_SUPPORT','notifikasi.view'),('IT_SUPPORT','sirs.view'),('IT_SUPPORT','sisrute.view')
) AS v(role_code, pat)
JOIN roles r ON r.code = v.role_code
JOIN permissions p ON p.code LIKE v.pat;

-- ---------------------------------------------------------------------------
-- Menu sidebar dinamis (ditampilkan bila user punya permission_code)
-- ---------------------------------------------------------------------------
INSERT INTO menus (code, title, icon, path, parent_id, permission_code, sort_order)
SELECT v.code, v.title, v.icon, v.path, p.id, v.perm, v.sort_order
FROM (VALUES
 -- level 1
 ('dashboard',      'Dashboard',            'home',            '/dashboard',            NULL, 'dashboard.view',            10),
 ('front_office',   'Front Office & Admisi','door-open',       NULL,                    NULL, 'registrasi.view',           20),
 ('rawat_jalan',    'Poliklinik',           'stethoscope',     NULL,                    NULL, 'poli.view',                 30),
 ('igd_inap',       'IGD & Rawat Inap',     'siren',           NULL,                    NULL, 'igd.view',                  40),
 ('bedah_penunjang','Bedah & Penunjang',    'scissors',        NULL,                    NULL, 'ok.view',                   50),
 ('lab_rad',        'Laboratorium & Radiologi','microscope',   NULL,                    NULL, 'lab.view',                  60),
 ('farmasi',        'Instalasi Farmasi',    'pill',            NULL,                    NULL, 'farmasi_resep.view',        70),
 ('kasir_tarif',    'Kasir & Tarif',        'wallet',          NULL,                    NULL, 'billing.view',              80),
 ('klaim',          'BPJS, Klaim & Asuransi','shield-check',   NULL,                    NULL, 'klaim.view',                90),
 ('non_medis',      'Gizi, Kantin & Parkir','utensils',        NULL,                    NULL, 'gizi.view',                100),
 ('logistik',       'Logistik & Aset',      'package',         NULL,                    NULL, 'gudang.view',              110),
 ('mutu',           'Mutu, K3 & Pendidikan','clipboard-check', NULL,                    NULL, 'mutu.view',                120),
 ('akuntansi',      'Akuntansi & Keuangan', 'calculator',      NULL,                    NULL, 'jurnal.view',              130),
 ('hris',           'HRIS & Payroll',       'users',           NULL,                    NULL, 'pegawai.view',             140),
 ('integrasi',      'Integrasi & Laporan',  'plug',            NULL,                    NULL, 'integrasi.view',           150),
 ('administrasi',   'Administrasi Sistem',  'settings',        NULL,                    NULL, 'user.view',                160)
) AS v(code, title, icon, path, parent_code, perm, sort_order)
LEFT JOIN menus p ON p.code = v.parent_code;

INSERT INTO menus (code, title, icon, path, parent_id, permission_code, sort_order)
SELECT v.code, v.title, v.icon, v.path, p.id, v.perm, v.sort_order
FROM (VALUES
 ('fo_pasien',      'Pasien (EMPI)',         'user-round',      '/front-office/pasien',       'front_office', 'pasien.view',        1),
 ('fo_booking',     'Booking & Antrean',     'calendar-clock',  '/front-office/booking',      'front_office', 'booking.view',       2),
 ('fo_antrean',     'Layar & Panggil Antrean','megaphone',      '/front-office/antrean',      'front_office', 'antrean.view',       3),
 ('fo_registrasi',  'Registrasi Kunjungan',  'clipboard-list',  '/front-office/registrasi',   'front_office', 'registrasi.view',    4),
 ('fo_adt',         'ADT & Peta Bed',        'bed',             '/front-office/adt',          'front_office', 'adt.view',           5),
 ('fo_cc',          'Customer Care',         'headset',         '/front-office/customer-care','front_office', 'customer_care.view', 6),

 ('rj_jadwal',      'Jadwal Dokter',         'calendar',        '/poliklinik/jadwal',         'rawat_jalan',  'jadwal_dokter.view', 1),
 ('rj_antrean',     'Antrean Poli (Perawat->Dokter)','list-ordered','/poliklinik/antrean',    'rawat_jalan',  'poli.view',          2),
 ('rj_rme',         'Rekam Medis Elektronik','file-heart',      '/poliklinik/rme',            'rawat_jalan',  'rme.view',           3),
 ('rj_konsul',      'Konsul & Surat Kontrol','messages-square', '/poliklinik/konsul',         'rawat_jalan',  'konsul.view',        4),

 ('igd_triase',     'IGD & Triase',          'activity',        '/igd',                       'igd_inap',     'igd.view',           1),
 ('ri_rawat_inap',  'Rawat Inap',            'bed-double',      '/rawat-inap',                'igd_inap',     'rawat_inap.view',    2),
 ('ri_icu',         'ICU / NICU / PICU',     'heart-pulse',     '/icu',                       'igd_inap',     'icu.view',           3),
 ('ri_vk',          'Kamar Bersalin (VK)',   'baby',            '/vk',                        'igd_inap',     'vk.view',            4),

 ('bp_ok',          'Kamar Operasi (IBS)',   'scissors',        '/bedah/ibs',                 'bedah_penunjang','ok.view',          1),
 ('bp_cathlab',     'Cath Lab',              'heart',           '/bedah/cathlab',             'bedah_penunjang','cathlab.view',     2),
 ('bp_endoskopi',   'Endoskopi',             'scan-eye',        '/bedah/endoskopi',           'bedah_penunjang','endoskopi.view',   3),
 ('bp_hd',          'Hemodialisis',          'droplets',        '/bedah/hemodialisis',        'bedah_penunjang','hemodialisis.view',4),
 ('bp_radioterapi', 'Radioterapi',           'radiation',       '/bedah/radioterapi',         'bedah_penunjang','radioterapi.view', 5),
 ('bp_rehab',       'Rehabilitasi Medik',    'accessibility',   '/bedah/rehab',               'bedah_penunjang','rehab_medik.view', 6),

 ('lr_lab',         'Laboratorium (LIS)',    'flask-conical',   '/penunjang/lab',             'lab_rad',      'lab.view',           1),
 ('lr_darah',       'Bank Darah (BDRS)',     'droplet',         '/penunjang/bank-darah',      'lab_rad',      'bank_darah.view',    2),
 ('lr_rad',         'Radiologi (RIS/PACS)',  'scan',            '/penunjang/radiologi',       'lab_rad',      'radiologi.view',     3),

 ('fa_resep',       'e-Resep & Dispensing',  'file-pen-line',   '/farmasi/resep',             'farmasi',      'farmasi_resep.view', 1),
 ('fa_racik',       'Peracikan & Steril',    'test-tubes',      '/farmasi/peracikan',         'farmasi',      'farmasi_racik.view', 2),
 ('fa_kemo',        'Kemoterapi',            'syringe',         '/farmasi/kemoterapi',        'farmasi',      'kemoterapi.view',    3),
 ('fa_stok',        'Stok, Batch & ED',      'boxes',           '/farmasi/stok',              'farmasi',      'farmasi_stok.view',  4),
 ('fa_pengadaan',   'Pengadaan Obat',        'truck',           '/farmasi/pengadaan',         'farmasi',      'farmasi_pengadaan.view',5),
 ('fa_master',      'Master Obat & Formularium','book-open',    '/farmasi/master',            'farmasi',      'farmasi_master.view',6),
 ('fa_produksi',    'Produksi Sediaan',      'factory',         '/farmasi/produksi',          'farmasi',      'farmasi_produksi.view',7),

 ('kt_tarif',       'Master Tarif Tindakan', 'tags',            '/kasir/tarif',               'kasir_tarif',  'tarif.view',         1),
 ('kt_billing',     'Billing Pasien',        'receipt',         '/kasir/billing',             'kasir_tarif',  'billing.view',       2),
 ('kt_kasir',       'Kasir & Pembayaran',    'banknote',        '/kasir/pembayaran',          'kasir_tarif',  'kasir.view',         3),
 ('kt_deposit',     'Deposit & Refund',      'piggy-bank',      '/kasir/deposit',             'kasir_tarif',  'deposit.view',       4),

 ('kl_bpjs',        'Bridging BPJS (SEP/MJKN)','shield',        '/klaim/bpjs',                'klaim',        'bpjs.view',          1),
 ('kl_eklaim',      'Workbench Koder & E-Klaim','file-search',  '/klaim/eklaim',              'klaim',        'eklaim.view',        2),
 ('kl_klaim',       'Tracking Klaim',        'file-check',      '/klaim/tracking',            'klaim',        'klaim.view',         3),
 ('kl_asuransi',    'Asuransi, GL & COB',    'file-badge',      '/klaim/asuransi',            'klaim',        'asuransi.view',      4),
 ('kl_csr',         'CSR & Subsidi Pasien',  'heart-handshake', '/klaim/csr',                 'klaim',        'csr.view',           5),

 ('nm_gizi',        'Instalasi Gizi',        'salad',           '/non-medis/gizi',            'non_medis',    'gizi.view',          1),
 ('nm_kantin',      'POS Kantin',            'coffee',          '/non-medis/kantin',          'non_medis',    'kantin.view',        2),
 ('nm_parkir',      'Parkir',                'car',             '/non-medis/parkir',          'non_medis',    'parkir.view',        3),
 ('nm_tenant',      'Tenant & Sewa Lahan',   'store',           '/non-medis/tenant',          'non_medis',    'tenant.view',        4),

 ('lg_gudang',      'Gudang Umum',           'warehouse',       '/logistik/gudang',           'logistik',     'gudang.view',        1),
 ('lg_procurement', 'E-Procurement (PR/PO)', 'shopping-cart',   '/logistik/procurement',      'logistik',     'procurement.view',   2),
 ('lg_vendor',      'Vendor & Kontrak',      'handshake',       '/logistik/vendor',           'logistik',     'vendor.view',        3),
 ('lg_aset',        'Aset & IPSRS',          'wrench',          '/logistik/aset',             'logistik',     'aset.view',          4),
 ('lg_cssd',        'CSSD',                  'shield-plus',     '/logistik/cssd',             'logistik',     'cssd.view',          5),
 ('lg_laundry',     'Laundry & Linen',       'shirt',           '/logistik/laundry',          'logistik',     'laundry.view',       6),
 ('lg_ambulans',    'Ambulans',              'ambulance',       '/logistik/ambulans',         'logistik',     'ambulans.view',      7),
 ('lg_eoffice',     'E-Office & SOP',        'mail',            '/logistik/e-office',         'logistik',     'eoffice.view',       8),

 ('mt_pmkp',        'Mutu & Keselamatan Pasien','badge-check',  '/mutu/pmkp',                 'mutu',         'mutu.view',          1),
 ('mt_ppi',         'PPI & Surveilans HAIs', 'bug',             '/mutu/ppi',                  'mutu',         'ppi.view',           2),
 ('mt_k3',          'K3RS & Limbah B3',      'hard-hat',        '/mutu/k3',                   'mutu',         'k3.view',            3),
 ('mt_forensik',    'Forensik & Kamar Jenazah','cross',         '/mutu/forensik',             'mutu',         'forensik.view',      4),
 ('mt_pendidikan',  'RS Pendidikan (PPDS/Koas)','graduation-cap','/mutu/pendidikan',          'mutu',         'pendidikan.view',    5),
 ('mt_helpdesk',    'Helpdesk IT',           'life-buoy',       '/mutu/helpdesk',             'mutu',         'helpdesk.view',      6),

 ('ak_coa',         'COA & Cost Center',     'list-tree',       '/akuntansi/coa',             'akuntansi',    'coa.view',           1),
 ('ak_jurnal',      'Jurnal & Buku Besar',   'book-text',       '/akuntansi/jurnal',          'akuntansi',    'jurnal.view',        2),
 ('ak_kasbank',     'Kas & Bank',            'landmark',        '/akuntansi/kas-bank',        'akuntansi',    'kas_bank.view',      3),
 ('ak_piutang',     'Piutang (AR)',          'hand-coins',      '/akuntansi/piutang',         'akuntansi',    'piutang.view',       4),
 ('ak_hutang',      'Hutang (AP)',           'credit-card',     '/akuntansi/hutang',          'akuntansi',    'hutang.view',        5),
 ('ak_anggaran',    'Anggaran (RBA) & BvA',  'target',          '/akuntansi/anggaran',        'akuntansi',    'anggaran.view',      6),
 ('ak_unitcost',    'Unit Cost',             'scale',           '/akuntansi/unit-cost',       'akuntansi',    'unit_cost.view',     7),
 ('ak_pajak',       'Pajak',                 'percent',         '/akuntansi/pajak',           'akuntansi',    'pajak.view',         8),
 ('ak_laporan',     'Laporan Keuangan',      'chart-no-axes-combined','/akuntansi/laporan',   'akuntansi',    'laporan_keuangan.view',9),

 ('hr_pegawai',     'Data Pegawai',          'id-card',         '/hris/pegawai',              'hris',         'pegawai.view',       1),
 ('hr_kredensial',  'Kredensial STR/SIP',    'badge',           '/hris/kredensial',           'hris',         'kredensial.view',    2),
 ('hr_shift',       'Shift & Presensi',      'clock',           '/hris/shift',                'hris',         'shift.view',         3),
 ('hr_cuti',        'Cuti & Lembur',         'plane',           '/hris/cuti',                 'hris',         'cuti.view',          4),
 ('hr_gaji_dokter', 'Gaji & Jasa Medis Dokter','stethoscope',   '/hris/gaji-dokter',          'hris',         'gaji_dokter.view',   5),
 ('hr_remun',       'Remunerasi',            'award',           '/hris/remunerasi',           'hris',         'remunerasi.view',    6),
 ('hr_payroll',     'Payroll & PPh 21',      'badge-dollar-sign','/hris/payroll',             'hris',         'payroll.view',       7),

 ('in_monitor',     'Integration Monitoring','radar',           '/integrasi/monitoring',      'integrasi',    'integrasi.view',     1),
 ('in_satusehat',   'SATUSEHAT & SIRS',      'cloud-upload',    '/integrasi/satusehat',       'integrasi',    'satusehat.view',     2),
 ('in_notifikasi',  'Notifikasi',            'bell',            '/integrasi/notifikasi',      'integrasi',    'notifikasi.view',    3),
 ('in_report',      'Report Builder',        'table-properties','/integrasi/report-builder',  'integrasi',    'report_builder.view',4),
 ('in_exec',        'Executive Dashboard',   'gauge',           '/integrasi/executive',       'integrasi',    'executive_dashboard.view',5),

 ('ad_user',        'User',                  'user-cog',        '/admin/user',                'administrasi', 'user.view',          1),
 ('ad_role',        'Role & Permission',     'key-round',       '/admin/role',                'administrasi', 'role.view',          2),
 ('ad_master',      'Master Data',           'database',        '/admin/master',              'administrasi', 'master_data.view',   3),
 ('ad_audit',       'Audit Trail',           'history',         '/admin/audit',               'administrasi', 'audit_log.view',     4),
 ('ad_setting',     'Pengaturan',            'sliders-horizontal','/admin/setting',           'administrasi', 'setting.view',       5)
) AS v(code, title, icon, path, parent_code, perm, sort_order)
JOIN menus p ON p.code = v.parent_code;

-- ---------------------------------------------------------------------------
-- User awal (hash bcrypt via pgcrypto, kompatibel dengan golang.org/x/crypto/bcrypt)
-- ---------------------------------------------------------------------------
INSERT INTO users (username, email, password_hash, full_name, role_id, must_change_password)
SELECT 'superadmin', 'superadmin@simrs.local', crypt('Admin@12345', gen_salt('bf', 10)), 'Super Administrator', r.id, TRUE
FROM roles r WHERE r.code = 'SUPERADMIN';

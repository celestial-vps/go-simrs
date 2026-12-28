-- =============================================================================
-- 000018 : Seed COA rumah sakit (kompatibel PSAK & BLU/BLUD), cost center awal,
--          periode fiskal 2026-2027, rekening kas/bank, aturan Auto-Journal Engine
-- =============================================================================

-- ------------------------- COA -------------------------
INSERT INTO coa_accounts (code, name, account_type, normal_balance, coa_standard)
SELECT v.code, v.name,
       CASE left(v.code,1) WHEN '1' THEN 'ASET' WHEN '2' THEN 'KEWAJIBAN' WHEN '3' THEN 'EKUITAS' WHEN '4' THEN 'PENDAPATAN' ELSE 'BEBAN' END,
       CASE WHEN left(v.code,1) IN ('1','5') THEN 'D' ELSE 'K' END,
       'KEDUANYA'
FROM (VALUES
 ('1','ASET'),
 ('1.1','Aset Lancar'),
 ('1.1.01','Kas dan Setara Kas'),
 ('1.1.01.01','Kas Besar'),
 ('1.1.01.02','Kas Kecil'),
 ('1.1.01.03','Kas Kasir Pelayanan'),
 ('1.1.01.04','Kas Kantin'),
 ('1.1.01.05','Kas Parkir'),
 ('1.1.01.10','Bank Operasional (Penerimaan)'),
 ('1.1.01.11','Bank Pengeluaran'),
 ('1.1.01.12','Bank Penampung QRIS/EDC/VA'),
 ('1.1.01.20','Kas Dalam Perjalanan (Clearing EDC/QRIS/VA)'),
 ('1.1.02','Piutang Usaha'),
 ('1.1.02.01','Piutang Pasien Umum'),
 ('1.1.02.02','Piutang BPJS Kesehatan'),
 ('1.1.02.03','Piutang Asuransi Swasta dan Korporat'),
 ('1.1.02.04','Piutang Sewa dan Utilitas Tenant'),
 ('1.1.02.05','Piutang Pasien Dalam Perawatan'),
 ('1.1.02.06','Piutang CSR dan Subsidi Pasien'),
 ('1.1.02.07','Piutang Pegawai'),
 ('1.1.02.09','Penyisihan Piutang Tak Tertagih'),
 ('1.1.03','Persediaan'),
 ('1.1.03.01','Persediaan Obat-obatan'),
 ('1.1.03.02','Persediaan Alkes dan BMHP'),
 ('1.1.03.03','Persediaan Darah'),
 ('1.1.03.04','Persediaan Bahan Makanan'),
 ('1.1.03.05','Persediaan Barang Kantin'),
 ('1.1.03.06','Persediaan Barang Umum dan ATK'),
 ('1.1.03.07','Persediaan Linen'),
 ('1.1.04','Uang Muka dan Biaya Dibayar Dimuka'),
 ('1.1.04.01','Uang Muka Vendor'),
 ('1.1.04.02','PPN Masukan'),
 ('1.1.04.03','PPh Dibayar Dimuka'),
 ('1.1.04.04','Biaya Dibayar Dimuka'),
 ('1.2','Aset Tetap'),
 ('1.2.01','Tanah'),
 ('1.2.02','Gedung dan Bangunan'),
 ('1.2.03','Peralatan dan Mesin Medis'),
 ('1.2.04','Peralatan dan Mesin Non-Medis'),
 ('1.2.05','Kendaraan dan Ambulans'),
 ('1.2.06','Inventaris Kantor'),
 ('1.2.07','Aset Dalam Pengerjaan'),
 ('1.2.12','Akumulasi Penyusutan Gedung dan Bangunan'),
 ('1.2.13','Akumulasi Penyusutan Peralatan Medis'),
 ('1.2.14','Akumulasi Penyusutan Peralatan Non-Medis'),
 ('1.2.15','Akumulasi Penyusutan Kendaraan dan Ambulans'),
 ('1.2.16','Akumulasi Penyusutan Inventaris Kantor'),
 ('1.3','Aset Lain-lain'),
 ('1.3.01','Aset Tak Berwujud (Perangkat Lunak SIMRS)'),
 ('1.3.11','Akumulasi Amortisasi Aset Tak Berwujud'),

 ('2','KEWAJIBAN'),
 ('2.1','Kewajiban Jangka Pendek'),
 ('2.1.01','Hutang Usaha'),
 ('2.1.01.01','Hutang Supplier Obat dan PBF'),
 ('2.1.01.02','Hutang Vendor Umum'),
 ('2.1.01.03','Hutang Konsinyasi'),
 ('2.1.01.04','Hutang Jasa Medis Dokter'),
 ('2.1.01.05','Hutang Jasa Pelayanan dan Remunerasi'),
 ('2.1.01.06','Hutang Gaji dan Tunjangan'),
 ('2.1.01.07','Hutang Fee Dokter Mitra'),
 ('2.1.01.08','Penerimaan Barang Belum Difakturkan (GR/IR)'),
 ('2.1.02','Pendapatan Diterima Dimuka dan Titipan'),
 ('2.1.02.01','Deposit Pasien'),
 ('2.1.02.02','Deposit Jaminan Tenant'),
 ('2.1.02.03','Pendapatan Sewa Diterima Dimuka'),
 ('2.1.02.04','Dana CSR Titipan'),
 ('2.1.02.05','Kelebihan Bayar Pasien'),
 ('2.1.03','Hutang Pajak'),
 ('2.1.03.01','PPN Keluaran'),
 ('2.1.03.02','Hutang PPh Pasal 21'),
 ('2.1.03.03','Hutang PPh Pasal 22/23'),
 ('2.1.03.04','Hutang PPh Pasal 4(2)'),
 ('2.1.03.05','Hutang PPh Pasal 25/29'),
 ('2.1.04','Hutang Iuran dan Potongan'),
 ('2.1.04.01','Hutang BPJS Kesehatan'),
 ('2.1.04.02','Hutang BPJS Ketenagakerjaan'),
 ('2.1.04.03','Hutang Potongan Pegawai Lainnya'),
 ('2.2','Kewajiban Jangka Panjang'),
 ('2.2.01','Hutang Bank Jangka Panjang'),

 ('3','EKUITAS'),
 ('3.1','Ekuitas'),
 ('3.1.01','Modal dan Ekuitas Awal'),
 ('3.1.02','Surplus (Defisit) Tahun Lalu'),
 ('3.1.03','Surplus (Defisit) Tahun Berjalan'),
 ('3.1.04','Dana Hibah dan Donasi Terikat'),
 ('3.1.05','Ikhtisar Laba Rugi'),

 ('4','PENDAPATAN'),
 ('4.1','Pendapatan Layanan'),
 ('4.1.01','Pendapatan Rawat Jalan'),
 ('4.1.02','Pendapatan Rawat Inap'),
 ('4.1.03','Pendapatan IGD'),
 ('4.1.04','Pendapatan Kamar Operasi'),
 ('4.1.05','Pendapatan Laboratorium'),
 ('4.1.06','Pendapatan Radiologi'),
 ('4.1.07','Pendapatan Penunjang Medis Lain (HD, Cath Lab, Endoskopi, Radioterapi)'),
 ('4.1.08','Pendapatan Rehabilitasi Medik'),
 ('4.1.09','Pendapatan Farmasi (Obat dan Alkes)'),
 ('4.1.10','Pendapatan Bank Darah'),
 ('4.1.11','Pendapatan Ambulans'),
 ('4.1.12','Pendapatan Visum dan Forensik'),
 ('4.1.13','Pendapatan Administrasi dan Layanan Lainnya'),
 ('4.2','Pendapatan Jasa Pelayanan'),
 ('4.2.01','Pendapatan Jasa Medis Dokter'),
 ('4.2.02','Pendapatan Jasa Perawat dan Tenaga Kesehatan'),
 ('4.3','Pendapatan APBN, APBD dan Hibah'),
 ('4.3.01','Pendapatan APBN/APBD'),
 ('4.3.02','Pendapatan Hibah'),
 ('4.3.03','Pendapatan dari Dana CSR Terpakai'),
 ('4.4','Pendapatan Usaha Lainnya'),
 ('4.4.01','Pendapatan Kantin'),
 ('4.4.02','Pendapatan Parkir'),
 ('4.4.03','Pendapatan Sewa Lahan dan Ruang'),
 ('4.4.04','Pendapatan Listrik dan Air Tenant'),
 ('4.4.05','Pendapatan Lain-lain'),
 ('4.5','Pendapatan Non-Operasional'),
 ('4.5.01','Pendapatan Bunga Bank'),
 ('4.5.02','Keuntungan Pelepasan Aset'),
 ('4.5.03','Selisih Kas Lebih'),
 ('4.9','Potongan dan Penyesuaian Pendapatan'),
 ('4.9.01','Diskon dan Potongan Layanan'),
 ('4.9.02','Selisih Klaim BPJS (Tarif Grouper di bawah Billing)'),
 ('4.9.03','Retur Penjualan Obat'),

 ('5','BEBAN'),
 ('5.1','Beban Pokok Pelayanan'),
 ('5.1.01','HPP Obat dan Alkes'),
 ('5.1.02','HPP BMHP dan Reagen'),
 ('5.1.03','HPP Darah'),
 ('5.1.04','HPP Makanan Pasien'),
 ('5.1.05','HPP Kantin'),
 ('5.1.06','Beban Persediaan Kedaluwarsa, Rusak dan Selisih Opname'),
 ('5.2','Beban Jasa Pelayanan'),
 ('5.2.01','Beban Jasa Medis Dokter Tetap'),
 ('5.2.02','Beban Fee Dokter Mitra'),
 ('5.2.03','Beban Jasa Perawat dan Tenaga Kesehatan'),
 ('5.2.04','Beban Remunerasi Non-Dokter'),
 ('5.2.05','Beban Uang Jaga dan Lembur'),
 ('5.3','Beban Pegawai'),
 ('5.3.01','Beban Gaji Pokok'),
 ('5.3.02','Beban Tunjangan'),
 ('5.3.03','Beban BPJS Pemberi Kerja'),
 ('5.3.04','Beban Makan Pegawai'),
 ('5.3.05','Beban Pendidikan dan Pelatihan'),
 ('5.3.06','Beban THR dan Bonus'),
 ('5.4','Beban Operasional'),
 ('5.4.01','Beban Listrik'),
 ('5.4.02','Beban Air'),
 ('5.4.03','Beban Telepon dan Internet'),
 ('5.4.04','Beban Pemeliharaan Gedung'),
 ('5.4.05','Beban Pemeliharaan Alat Medis (IPSRS)'),
 ('5.4.06','Beban Kalibrasi Alat Kesehatan'),
 ('5.4.07','Beban ATK dan Perlengkapan Kantor'),
 ('5.4.08','Beban Kebersihan dan Limbah B3'),
 ('5.4.09','Beban Laundry'),
 ('5.4.10','Beban Penyusutan Aset Tetap'),
 ('5.4.11','Beban Amortisasi'),
 ('5.4.12','Beban Sewa'),
 ('5.4.13','Beban Asuransi'),
 ('5.4.14','Beban Perjalanan Dinas'),
 ('5.4.15','Beban Administrasi Bank dan MDR'),
 ('5.4.16','Beban Piutang Tak Tertagih'),
 ('5.4.17','Beban Teknologi Informasi dan Lisensi'),
 ('5.4.18','Beban BBM Ambulans dan Kendaraan'),
 ('5.4.19','Beban Pajak dan Retribusi'),
 ('5.4.99','Beban Operasional Lainnya'),
 ('5.5','Beban Non-Operasional'),
 ('5.5.01','Beban Bunga'),
 ('5.5.02','Kerugian Pelepasan Aset'),
 ('5.5.03','Selisih Kas Kurang'),
 ('5.5.04','Beban Pajak Penghasilan Badan')
) AS v(code, name);

-- Hierarki, level, postable (akun daun), kontra, laporan, arus kas
UPDATE coa_accounts c SET parent_id = p.id
FROM coa_accounts p
WHERE p.code = regexp_replace(c.code, '\.[^.]+$', '') AND c.code LIKE '%.%';

UPDATE coa_accounts c
SET level_no = array_length(string_to_array(c.code, '.'), 1),
    is_postable = NOT EXISTS (SELECT 1 FROM coa_accounts k WHERE k.parent_id = c.id);

UPDATE coa_accounts SET is_contra = TRUE,
    normal_balance = CASE normal_balance WHEN 'D' THEN 'K' ELSE 'D' END
WHERE code IN ('1.1.02.09','1.2.12','1.2.13','1.2.14','1.2.15','1.2.16','1.3.11','4.9.01','4.9.02','4.9.03');

UPDATE coa_accounts SET report_section = CASE
    WHEN code LIKE '1.1%' THEN 'ASET_LANCAR'
    WHEN code LIKE '1.2%' OR code LIKE '1.3%' THEN 'ASET_TIDAK_LANCAR'
    WHEN code LIKE '2.1%' THEN 'KEWAJIBAN_JANGKA_PENDEK'
    WHEN code LIKE '2.2%' THEN 'KEWAJIBAN_JANGKA_PANJANG'
    WHEN code LIKE '3%'   THEN 'EKUITAS'
    WHEN code LIKE '4.5%' THEN 'PENDAPATAN_NON_OPERASIONAL'
    WHEN code LIKE '4%'   THEN 'PENDAPATAN_OPERASIONAL'
    WHEN code LIKE '5.1%' THEN 'BEBAN_POKOK'
    WHEN code LIKE '5.5%' THEN 'BEBAN_NON_OPERASIONAL'
    WHEN code LIKE '5%'   THEN 'BEBAN_OPERASIONAL' END;

UPDATE coa_accounts SET cashflow_category = CASE
    WHEN code LIKE '1.1.01%' THEN 'KAS'
    WHEN code LIKE '1.2%' OR code LIKE '1.3%' THEN 'INVESTASI'
    WHEN code LIKE '2.2%' OR code LIKE '3%' THEN 'PENDANAAN'
    ELSE 'OPERASI' END;

-- Pendapatan layanan & beban wajib cost center (agar laporan per unit/poli/bangsal akurat)
UPDATE coa_accounts SET requires_cost_center = TRUE
WHERE is_postable AND (code LIKE '4.1.%' OR code LIKE '4.2.%' OR code LIKE '4.4.%' OR code LIKE '5.1.%' OR code LIKE '5.2.%' OR code LIKE '5.3.%' OR code LIKE '5.4.%');

-- ------------------------- Cost center awal -------------------------
INSERT INTO cost_centers (code, name, center_type) VALUES
 ('CC-UMUM',  'Umum / Belum Dialokasikan',        'ADMINISTRASI'),
 ('CC-ADM',   'Administrasi & Manajemen',         'ADMINISTRASI'),
 ('CC-RJ',    'Rawat Jalan (Poliklinik)',         'PENDAPATAN'),
 ('CC-RI',    'Rawat Inap',                       'PENDAPATAN'),
 ('CC-IGD',   'IGD',                              'PENDAPATAN'),
 ('CC-ICU',   'Perawatan Kritis (ICU/NICU/PICU)', 'PENDAPATAN'),
 ('CC-OK',    'Kamar Operasi & Anestesi',         'PENDAPATAN'),
 ('CC-VK',    'Kamar Bersalin',                   'PENDAPATAN'),
 ('CC-LAB',   'Laboratorium',                     'PENUNJANG_MEDIS'),
 ('CC-RAD',   'Radiologi',                        'PENUNJANG_MEDIS'),
 ('CC-FARM',  'Instalasi Farmasi',                'PENUNJANG_MEDIS'),
 ('CC-HD',    'Hemodialisis',                     'PENDAPATAN'),
 ('CC-REHAB', 'Rehabilitasi Medik',               'PENDAPATAN'),
 ('CC-BDRS',  'Bank Darah',                       'PENUNJANG_MEDIS'),
 ('CC-GIZI',  'Instalasi Gizi',                   'PENUNJANG_MEDIS'),
 ('CC-CSSD',  'CSSD',                             'PENUNJANG_UMUM'),
 ('CC-LAUN',  'Laundry',                          'PENUNJANG_UMUM'),
 ('CC-IPSRS', 'IPSRS & Pemeliharaan',             'PENUNJANG_UMUM'),
 ('CC-LOG',   'Logistik & Gudang Umum',           'PENUNJANG_UMUM'),
 ('CC-AMB',   'Ambulans',                         'PENDAPATAN'),
 ('CC-KANT',  'Kantin',                           'KOMERSIAL'),
 ('CC-PARK',  'Parkir',                           'KOMERSIAL'),
 ('CC-TEN',   'Tenant dan Sewa Lahan',            'KOMERSIAL'),
 ('CC-IT',    'Teknologi Informasi',              'PENUNJANG_UMUM'),
 ('CC-HRD',   'SDM & Pendidikan',                 'ADMINISTRASI'),
 ('CC-KEU',   'Keuangan & Akuntansi',             'ADMINISTRASI'),
 ('CC-MUTU',  'Mutu, PPI & K3RS',                 'PENUNJANG_UMUM'),
 ('CC-FOREN', 'Forensik dan Kamar Jenazah',       'PENDAPATAN');

-- ------------------------- Periode fiskal 2026-2027 -------------------------
INSERT INTO fiscal_periods (fiscal_year, period_month, start_date, end_date, status)
SELECT EXTRACT(YEAR FROM d)::smallint, EXTRACT(MONTH FROM d)::smallint,
       d::date, (d + interval '1 month - 1 day')::date, 'OPEN'
FROM generate_series('2026-01-01'::date, '2027-12-01'::date, interval '1 month') AS d;

-- ------------------------- Rekening kas & bank -------------------------
INSERT INTO bank_accounts (code, account_name, bank_name, account_kind, coa_id)
SELECT v.code, v.account_name, v.bank_name, v.kind, a.id
FROM (VALUES
 ('KAS-BESAR',  'Kas Besar',                    NULL,           'KAS',  '1.1.01.01'),
 ('KAS-KECIL',  'Kas Kecil',                    NULL,           'KAS',  '1.1.01.02'),
 ('KAS-KASIR',  'Kas Kasir Pelayanan',          NULL,           'KAS',  '1.1.01.03'),
 ('KAS-KANTIN', 'Kas Kantin',                   NULL,           'KAS',  '1.1.01.04'),
 ('KAS-PARKIR', 'Kas Parkir',                   NULL,           'KAS',  '1.1.01.05'),
 ('BANK-OPS',   'Rekening Operasional RS',      'Bank Mandiri', 'BANK', '1.1.01.10'),
 ('BANK-KELUAR','Rekening Pengeluaran RS',      'Bank BNI',     'BANK', '1.1.01.11'),
 ('BANK-PNP',   'Rekening Penampung QRIS/EDC/VA','Bank BRI',    'BANK', '1.1.01.12')
) AS v(code, account_name, bank_name, kind, coa_code)
JOIN coa_accounts a ON a.code = v.coa_code;

-- ------------------------- Aturan Auto-Journal Engine -------------------------
-- Konvensi resolver / amount_key (diimplementasikan di pkg/accounting_engine):
--   REVENUE_BY_TARIFF_GROUP  : satu baris kredit per kelompok tarif (tariff_groups.revenue_coa_id), nilai dari payload.revenue_by_group
--   BANK_ACCOUNT             : akun COA dari bank_accounts.id pada payload.bank_account_id
--   CASH_BY_PAYMENT_METHOD   : TUNAI -> kas kasir/kantin/parkir sesuai modul, EDC/QRIS/VA -> 1.1.01.20
--   AR_BY_INVOICE_TYPE       : PASIEN 1.1.02.01, BPJS 1.1.02.02, ASURANSI 1.1.02.03, TENANT 1.1.02.04, CSR 1.1.02.06
--   AP_BY_VENDOR_TYPE        : PBF 2.1.01.01, lainnya 2.1.01.02, KONSINYASI 2.1.01.03
--   ASSET_BY_CATEGORY / ACCUM_DEPRECIATION_BY_CATEGORY / DEPRECIATION_EXPENSE : dari asset_categories
--   TAX_ACCOUNT              : akun hutang pajak sesuai payload.tax_type
-- Baris dengan nilai 0 dilewati oleh engine. Jurnal harus seimbang, kalau tidak engine menolak.
INSERT INTO auto_journal_rules (rule_code, source_module, event_type, description) VALUES
 ('KASIR_INVOICE_PASIEN',     'KASIR',    'INVOICE_TERBIT',     'Pengakuan pendapatan & piutang invoice pasien umum'),
 ('KASIR_INVOICE_BPJS',       'KASIR',    'INVOICE_TERBIT',     'Pengakuan pendapatan & piutang BPJS Kesehatan'),
 ('KASIR_INVOICE_ASURANSI',   'KASIR',    'INVOICE_TERBIT',     'Pengakuan pendapatan & piutang asuransi/korporat'),
 ('KASIR_INVOICE_CSR',        'KASIR',    'INVOICE_TERBIT',     'Pengakuan pendapatan & piutang CSR/subsidi'),
 ('KASIR_PAYMENT_TUNAI',      'KASIR',    'PEMBAYARAN_TUNAI',   'Penerimaan tunai di kasir'),
 ('KASIR_PAYMENT_NONTUNAI',   'KASIR',    'PEMBAYARAN_NONTUNAI','Penerimaan EDC/QRIS/VA masuk clearing'),
 ('KASIR_DEPOSIT_TERIMA',     'KASIR',    'DEPOSIT_DITERIMA',   'Deposit pasien diterima'),
 ('KASIR_DEPOSIT_PAKAI',      'KASIR',    'DEPOSIT_DIPAKAI',    'Deposit dipakai melunasi invoice'),
 ('KASIR_DEPOSIT_REFUND',     'KASIR',    'DEPOSIT_REFUND',     'Pengembalian sisa deposit'),
 ('KASIR_REFUND_PEMBAYARAN',  'KASIR',    'REFUND',             'Refund kelebihan pembayaran'),
 ('KASIR_SETOR_BANK',         'KASIR',    'SETORAN_BANK',       'Setoran kas kasir ke bank'),
 ('KASIR_SELISIH_KURANG',     'KASIR',    'SELISIH_KAS',        'Selisih kas kasir kurang'),
 ('KASIR_SELISIH_LEBIH',      'KASIR',    'SELISIH_KAS',        'Selisih kas kasir lebih'),
 ('SETTLEMENT_QRIS_EDC_VA',   'KASIR',    'SETTLEMENT',         'Settlement QRIS/EDC/VA dari clearing ke bank dikurangi MDR'),
 ('KLAIM_SETTLEMENT_BPJS',    'KLAIM',    'KLAIM_CAIR',         'Pelunasan klaim BPJS dengan selisih tarif grouper terhadap billing'),
 ('AR_RECEIPT',               'AR',       'PENERIMAAN_PIUTANG', 'Penerimaan pelunasan piutang (asuransi, tenant, CSR, lainnya)'),
 ('CSR_PENERIMAAN_DANA',      'CSR',      'DANA_DITERIMA',      'Penerimaan dana CSR/donasi'),
 ('CSR_ALOKASI',              'CSR',      'ALOKASI_PASIEN',     'Alokasi dana CSR untuk pasien tidak mampu'),
 ('FARMASI_DISPENSING_HPP',   'FARMASI',  'OBAT_DISERAHKAN',    'HPP obat/alkes yang diserahkan'),
 ('FARMASI_PENERIMAAN',       'FARMASI',  'GR_POSTING',         'Penerimaan obat dari PBF (GR/IR)'),
 ('FARMASI_KONSINYASI_PAKAI', 'FARMASI',  'KONSINYASI_TERPAKAI','Pengakuan hutang konsinyasi saat barang terpakai'),
 ('FARMASI_RETUR_VENDOR',     'FARMASI',  'RETUR_VENDOR',       'Retur obat ke PBF'),
 ('FARMASI_PEMUSNAHAN',       'FARMASI',  'PEMUSNAHAN',         'Pemusnahan obat kedaluwarsa/rusak'),
 ('FARMASI_OPNAME_KURANG',    'FARMASI',  'OPNAME',             'Selisih opname kurang'),
 ('FARMASI_OPNAME_LEBIH',     'FARMASI',  'OPNAME',             'Selisih opname lebih'),
 ('FARMASI_PRODUKSI',         'FARMASI',  'PRODUKSI_SELESAI',   'Produksi sediaan farmasi internal (HPP)'),
 ('GUDANG_PENERIMAAN',        'GUDANG',   'GR_POSTING',         'Penerimaan barang umum (GR/IR)'),
 ('GUDANG_PEMAKAIAN',         'GUDANG',   'PEMAKAIAN',          'Pemakaian barang umum ke unit'),
 ('AP_FAKTUR_VENDOR',         'AP',       'FAKTUR_DISETUJUI',   'Faktur vendor setelah 3-way matching'),
 ('AP_PEMBAYARAN',            'AP',       'PEMBAYARAN_VENDOR',  'Pembayaran hutang vendor/PBF'),
 ('KANTIN_PENJUALAN',         'KANTIN',   'PENJUALAN',          'Penjualan kantin / kafetaria'),
 ('KANTIN_HPP',               'KANTIN',   'PENJUALAN',          'HPP penjualan kantin'),
 ('PARKIR_SETORAN',           'PARKIR',   'SETORAN_HARIAN',     'Rekonsiliasi setoran harian parkir'),
 ('TENANT_INVOICE',           'TENANT',   'INVOICE_BULANAN',    'Tagihan sewa & utilitas tenant ke pendapatan lain-lain'),
 ('ASET_PEMBELIAN',           'ASET',     'AKUISISI',           'Perolehan aset tetap dari faktur vendor'),
 ('ASET_PENYUSUTAN',          'ASET',     'PENYUSUTAN_BULANAN', 'Penyusutan aset tetap bulanan'),
 ('JASA_MEDIS_DOKTER',        'PAYROLL',  'JASMED_SIAP_BAYAR',  'Pengakuan jasa medis & fee dokter dari billing lunas/klaim cair'),
 ('PAYROLL_PEGAWAI',          'PAYROLL',  'PAYROLL_FINAL',      'Akrual payroll pegawai & remunerasi'),
 ('PAYROLL_DOKTER',           'PAYROLL',  'PAYROLL_FINAL',      'Akrual payroll dokter (gaji, uang jaga, jasa medis, PPh 21)'),
 ('PAYROLL_PEMBAYARAN',       'PAYROLL',  'PAYROLL_DIBAYAR',    'Pembayaran gaji via transfer bank'),
 ('PAJAK_SETOR',              'PAJAK',    'SETOR_PAJAK',        'Penyetoran pajak ke kas negara'),
 ('BANK_BIAYA',               'BANK',     'BIAYA_BANK',         'Biaya administrasi bank'),
 ('BANK_BUNGA',               'BANK',     'BUNGA_BANK',         'Bunga rekening bank');

INSERT INTO auto_journal_rule_lines (rule_id, line_order, side, account_id, account_resolver, amount_key, description)
SELECT r.id, v.ord, v.side, a.id, v.resolver, v.amount_key, v.descr
FROM (VALUES
 ('KASIR_INVOICE_PASIEN',   1,'D','1.1.02.01',NULL,                        'total',            'Piutang pasien umum'),
 ('KASIR_INVOICE_PASIEN',   2,'K',NULL,       'REVENUE_BY_TARIFF_GROUP',   'revenue_by_group', 'Pendapatan layanan per kelompok tarif'),
 ('KASIR_INVOICE_PASIEN',   3,'K','2.1.03.01',NULL,                        'tax',              'PPN keluaran (jika ada)'),
 ('KASIR_INVOICE_BPJS',     1,'D','1.1.02.02',NULL,                        'total',            'Piutang BPJS Kesehatan'),
 ('KASIR_INVOICE_BPJS',     2,'K',NULL,       'REVENUE_BY_TARIFF_GROUP',   'revenue_by_group', 'Pendapatan layanan per kelompok tarif'),
 ('KASIR_INVOICE_ASURANSI', 1,'D','1.1.02.03',NULL,                        'total',            'Piutang asuransi/korporat'),
 ('KASIR_INVOICE_ASURANSI', 2,'K',NULL,       'REVENUE_BY_TARIFF_GROUP',   'revenue_by_group', 'Pendapatan layanan per kelompok tarif'),
 ('KASIR_INVOICE_ASURANSI', 3,'K','2.1.03.01',NULL,                        'tax',              'PPN keluaran (jika ada)'),
 ('KASIR_INVOICE_CSR',      1,'D','1.1.02.06',NULL,                        'total',            'Piutang CSR/subsidi'),
 ('KASIR_INVOICE_CSR',      2,'K',NULL,       'REVENUE_BY_TARIFF_GROUP',   'revenue_by_group', 'Pendapatan layanan per kelompok tarif'),
 ('KASIR_PAYMENT_TUNAI',    1,'D','1.1.01.03',NULL,                        'amount',           'Kas kasir pelayanan'),
 ('KASIR_PAYMENT_TUNAI',    2,'K','1.1.02.01',NULL,                        'amount',           'Pelunasan piutang pasien'),
 ('KASIR_PAYMENT_NONTUNAI', 1,'D','1.1.01.20',NULL,                        'amount',           'Clearing EDC/QRIS/VA'),
 ('KASIR_PAYMENT_NONTUNAI', 2,'K','1.1.02.01',NULL,                        'amount',           'Pelunasan piutang pasien'),
 ('KASIR_DEPOSIT_TERIMA',   1,'D',NULL,       'CASH_BY_PAYMENT_METHOD',    'amount',           'Kas/clearing penerimaan deposit'),
 ('KASIR_DEPOSIT_TERIMA',   2,'K','2.1.02.01',NULL,                        'amount',           'Deposit pasien'),
 ('KASIR_DEPOSIT_PAKAI',    1,'D','2.1.02.01',NULL,                        'amount',           'Deposit pasien dipakai'),
 ('KASIR_DEPOSIT_PAKAI',    2,'K','1.1.02.01',NULL,                        'amount',           'Pelunasan piutang pasien'),
 ('KASIR_DEPOSIT_REFUND',   1,'D','2.1.02.01',NULL,                        'amount',           'Deposit dikembalikan'),
 ('KASIR_DEPOSIT_REFUND',   2,'K','1.1.01.03',NULL,                        'amount',           'Kas kasir pelayanan'),
 ('KASIR_REFUND_PEMBAYARAN',1,'D','1.1.02.01',NULL,                        'amount',           'Piutang pasien (koreksi)'),
 ('KASIR_REFUND_PEMBAYARAN',2,'K','1.1.01.03',NULL,                        'amount',           'Kas kasir pelayanan'),
 ('KASIR_SETOR_BANK',       1,'D',NULL,       'BANK_ACCOUNT',              'amount',           'Bank penerima setoran'),
 ('KASIR_SETOR_BANK',       2,'K','1.1.01.03',NULL,                        'amount',           'Kas kasir pelayanan'),
 ('KASIR_SELISIH_KURANG',   1,'D','5.5.03',   NULL,                        'amount',           'Selisih kas kurang'),
 ('KASIR_SELISIH_KURANG',   2,'K','1.1.01.03',NULL,                        'amount',           'Kas kasir pelayanan'),
 ('KASIR_SELISIH_LEBIH',    1,'D','1.1.01.03',NULL,                        'amount',           'Kas kasir pelayanan'),
 ('KASIR_SELISIH_LEBIH',    2,'K','4.5.03',   NULL,                        'amount',           'Selisih kas lebih'),
 ('SETTLEMENT_QRIS_EDC_VA', 1,'D',NULL,       'BANK_ACCOUNT',              'net_amount',       'Dana settlement diterima bank'),
 ('SETTLEMENT_QRIS_EDC_VA', 2,'D','5.4.15',   NULL,                        'mdr_fee',          'MDR / biaya merchant'),
 ('SETTLEMENT_QRIS_EDC_VA', 3,'K','1.1.01.20',NULL,                        'gross_amount',     'Pelepasan clearing'),
 ('KLAIM_SETTLEMENT_BPJS',  1,'D',NULL,       'BANK_ACCOUNT',              'paid_amount',      'Dana klaim diterima'),
 ('KLAIM_SETTLEMENT_BPJS',  2,'D','4.9.02',   NULL,                        'shortfall',        'Selisih klaim kurang dari billing'),
 ('KLAIM_SETTLEMENT_BPJS',  3,'K','1.1.02.02',NULL,                        'invoice_total',    'Pelunasan piutang BPJS'),
 ('KLAIM_SETTLEMENT_BPJS',  4,'K','4.4.05',   NULL,                        'surplus',          'Selisih klaim lebih dari billing'),
 ('AR_RECEIPT',             1,'D',NULL,       'BANK_ACCOUNT',              'amount',           'Penerimaan bank'),
 ('AR_RECEIPT',             2,'D','1.1.04.03',NULL,                        'wht_amount',       'PPh dibayar dimuka (dipotong pembayar)'),
 ('AR_RECEIPT',             3,'K',NULL,       'AR_BY_INVOICE_TYPE',        'total_settled',    'Pelunasan piutang'),
 ('CSR_PENERIMAAN_DANA',    1,'D',NULL,       'BANK_ACCOUNT',              'amount',           'Dana CSR diterima'),
 ('CSR_PENERIMAAN_DANA',    2,'K','2.1.02.04',NULL,                        'amount',           'Dana CSR titipan'),
 ('CSR_ALOKASI',            1,'D','2.1.02.04',NULL,                        'amount',           'Dana CSR dipakai'),
 ('CSR_ALOKASI',            2,'K','1.1.02.06',NULL,                        'amount',           'Pelunasan piutang CSR'),
 ('FARMASI_DISPENSING_HPP', 1,'D','5.1.01',   NULL,                        'cogs',             'HPP obat dan alkes'),
 ('FARMASI_DISPENSING_HPP', 2,'K','1.1.03.01',NULL,                        'cogs',             'Persediaan obat'),
 ('FARMASI_PENERIMAAN',     1,'D','1.1.03.01',NULL,                        'subtotal',         'Persediaan obat'),
 ('FARMASI_PENERIMAAN',     2,'K','2.1.01.08',NULL,                        'subtotal',         'GR/IR'),
 ('FARMASI_KONSINYASI_PAKAI',1,'D','5.1.01',  NULL,                        'amount',           'HPP obat konsinyasi'),
 ('FARMASI_KONSINYASI_PAKAI',2,'K','2.1.01.03',NULL,                       'amount',           'Hutang konsinyasi'),
 ('FARMASI_RETUR_VENDOR',   1,'D','2.1.01.08',NULL,                        'amount',           'Pembalikan GR/IR'),
 ('FARMASI_RETUR_VENDOR',   2,'K','1.1.03.01',NULL,                        'amount',           'Persediaan obat'),
 ('FARMASI_PEMUSNAHAN',     1,'D','5.1.06',   NULL,                        'amount',           'Beban obat kedaluwarsa/rusak'),
 ('FARMASI_PEMUSNAHAN',     2,'K','1.1.03.01',NULL,                        'amount',           'Persediaan obat'),
 ('FARMASI_OPNAME_KURANG',  1,'D','5.1.06',   NULL,                        'amount',           'Selisih opname kurang'),
 ('FARMASI_OPNAME_KURANG',  2,'K','1.1.03.01',NULL,                        'amount',           'Persediaan obat'),
 ('FARMASI_OPNAME_LEBIH',   1,'D','1.1.03.01',NULL,                        'amount',           'Persediaan obat'),
 ('FARMASI_OPNAME_LEBIH',   2,'K','5.1.06',   NULL,                        'amount',           'Selisih opname lebih'),
 ('FARMASI_PRODUKSI',       1,'D','1.1.03.01',NULL,                        'total_cost',       'Persediaan hasil produksi'),
 ('FARMASI_PRODUKSI',       2,'K','1.1.03.01',NULL,                        'material_cost',    'Bahan baku terpakai'),
 ('FARMASI_PRODUKSI',       3,'K','5.3.02',   NULL,                        'labor_cost',       'Biaya tenaga kerja dikapitalisasi'),
 ('FARMASI_PRODUKSI',       4,'K','5.4.99',   NULL,                        'overhead_cost',    'Overhead dikapitalisasi'),
 ('GUDANG_PENERIMAAN',      1,'D','1.1.03.06',NULL,                        'subtotal',         'Persediaan barang umum'),
 ('GUDANG_PENERIMAAN',      2,'K','2.1.01.08',NULL,                        'subtotal',         'GR/IR'),
 ('GUDANG_PEMAKAIAN',       1,'D','5.4.07',   NULL,                        'amount',           'Beban pemakaian barang umum'),
 ('GUDANG_PEMAKAIAN',       2,'K','1.1.03.06',NULL,                        'amount',           'Persediaan barang umum'),
 ('AP_FAKTUR_VENDOR',       1,'D','2.1.01.08',NULL,                        'dpp',              'Pembalikan GR/IR'),
 ('AP_FAKTUR_VENDOR',       2,'D','1.1.04.02',NULL,                        'tax',              'PPN masukan'),
 ('AP_FAKTUR_VENDOR',       3,'K',NULL,       'AP_BY_VENDOR_TYPE',         'total',            'Hutang usaha'),
 ('AP_PEMBAYARAN',          1,'D',NULL,       'AP_BY_VENDOR_TYPE',         'total_settled',    'Pelunasan hutang usaha'),
 ('AP_PEMBAYARAN',          2,'K',NULL,       'BANK_ACCOUNT',              'amount',           'Pengeluaran bank'),
 ('AP_PEMBAYARAN',          3,'K','2.1.03.03',NULL,                        'wht_amount',       'PPh 22/23 dipotong'),
 ('KANTIN_PENJUALAN',       1,'D',NULL,       'CASH_BY_PAYMENT_METHOD',    'total',            'Kas/clearing penjualan kantin'),
 ('KANTIN_PENJUALAN',       2,'K','4.4.01',   NULL,                        'net_sales',        'Pendapatan kantin'),
 ('KANTIN_PENJUALAN',       3,'K','2.1.03.01',NULL,                        'tax',              'PPN keluaran'),
 ('KANTIN_HPP',             1,'D','5.1.05',   NULL,                        'cogs',             'HPP kantin'),
 ('KANTIN_HPP',             2,'K','1.1.03.05',NULL,                        'cogs',             'Persediaan kantin'),
 ('PARKIR_SETORAN',         1,'D','1.1.01.01',NULL,                        'deposited_amount', 'Setoran parkir ke kas besar'),
 ('PARKIR_SETORAN',         2,'D','5.5.03',   NULL,                        'shortage',         'Selisih setoran kurang'),
 ('PARKIR_SETORAN',         3,'K','4.4.02',   NULL,                        'system_amount',    'Pendapatan parkir'),
 ('PARKIR_SETORAN',         4,'K','4.5.03',   NULL,                        'overage',          'Selisih setoran lebih'),
 ('TENANT_INVOICE',         1,'D','1.1.02.04',NULL,                        'total',            'Piutang tenant'),
 ('TENANT_INVOICE',         2,'K','4.4.03',   NULL,                        'rent',             'Pendapatan sewa lahan/ruang'),
 ('TENANT_INVOICE',         3,'K','4.4.04',   NULL,                        'utility',          'Pendapatan listrik/air tenant'),
 ('TENANT_INVOICE',         4,'K','2.1.03.01',NULL,                        'tax',              'PPN keluaran'),
 ('ASET_PEMBELIAN',         1,'D',NULL,       'ASSET_BY_CATEGORY',         'amount',           'Aset tetap'),
 ('ASET_PEMBELIAN',         2,'K','2.1.01.02',NULL,                        'amount',           'Hutang vendor umum'),
 ('ASET_PENYUSUTAN',        1,'D',NULL,       'DEPRECIATION_EXPENSE',      'amount',           'Beban penyusutan'),
 ('ASET_PENYUSUTAN',        2,'K',NULL,       'ACCUM_DEPRECIATION_BY_CATEGORY','amount',       'Akumulasi penyusutan'),
 ('JASA_MEDIS_DOKTER',      1,'D','5.2.01',   NULL,                        'jasa_medis_tetap', 'Beban jasa medis dokter tetap'),
 ('JASA_MEDIS_DOKTER',      2,'D','5.2.02',   NULL,                        'fee_mitra',        'Beban fee dokter mitra'),
 ('JASA_MEDIS_DOKTER',      3,'K','2.1.01.04',NULL,                        'jasa_medis_tetap', 'Hutang jasa medis dokter'),
 ('JASA_MEDIS_DOKTER',      4,'K','2.1.01.07',NULL,                        'fee_mitra',        'Hutang fee dokter mitra'),
 ('PAYROLL_PEGAWAI',        1,'D','5.3.01',   NULL,                        'base_salary',      'Gaji pokok'),
 ('PAYROLL_PEGAWAI',        2,'D','5.3.02',   NULL,                        'allowances',       'Tunjangan'),
 ('PAYROLL_PEGAWAI',        3,'D','5.2.05',   NULL,                        'duty_overtime',    'Uang jaga dan lembur'),
 ('PAYROLL_PEGAWAI',        4,'D','5.2.04',   NULL,                        'remuneration',     'Remunerasi non-dokter'),
 ('PAYROLL_PEGAWAI',        5,'D','5.3.03',   NULL,                        'employer_bpjs',    'BPJS pemberi kerja'),
 ('PAYROLL_PEGAWAI',        6,'K','2.1.01.06',NULL,                        'net_pay',          'Hutang gaji'),
 ('PAYROLL_PEGAWAI',        7,'K','2.1.03.02',NULL,                        'pph21',            'Hutang PPh 21'),
 ('PAYROLL_PEGAWAI',        8,'K','2.1.04.01',NULL,                        'bpjs_kes_payable', 'Hutang BPJS Kesehatan'),
 ('PAYROLL_PEGAWAI',        9,'K','2.1.04.02',NULL,                        'bpjs_tk_payable',  'Hutang BPJS Ketenagakerjaan'),
 ('PAYROLL_PEGAWAI',       10,'K','2.1.04.03',NULL,                        'other_deductions', 'Hutang potongan lainnya'),
 ('PAYROLL_DOKTER',         1,'D','5.3.01',   NULL,                        'base_salary',      'Gaji pokok dokter'),
 ('PAYROLL_DOKTER',         2,'D','5.3.02',   NULL,                        'allowances',       'Tunjangan fungsional'),
 ('PAYROLL_DOKTER',         3,'D','5.2.05',   NULL,                        'duty_overtime',    'Uang jaga'),
 ('PAYROLL_DOKTER',         4,'D','5.2.02',   NULL,                        'minimum_guarantee_topup','Top-up minimum guarantee dokter mitra'),
 ('PAYROLL_DOKTER',         5,'D','2.1.01.04',NULL,                        'medical_fee_tetap','Pelunasan hutang jasa medis dokter tetap'),
 ('PAYROLL_DOKTER',         6,'D','2.1.01.07',NULL,                        'medical_fee_mitra','Pelunasan hutang fee dokter mitra'),
 ('PAYROLL_DOKTER',         7,'D','5.3.03',   NULL,                        'employer_bpjs',    'BPJS pemberi kerja'),
 ('PAYROLL_DOKTER',         8,'K','2.1.01.06',NULL,                        'net_pay',          'Hutang gaji dan jasa dokter'),
 ('PAYROLL_DOKTER',         9,'K','2.1.03.02',NULL,                        'pph21',            'Hutang PPh 21'),
 ('PAYROLL_DOKTER',        10,'K','2.1.04.01',NULL,                        'bpjs_kes_payable', 'Hutang BPJS Kesehatan'),
 ('PAYROLL_DOKTER',        11,'K','2.1.04.02',NULL,                        'bpjs_tk_payable',  'Hutang BPJS Ketenagakerjaan'),
 ('PAYROLL_PEMBAYARAN',     1,'D','2.1.01.06',NULL,                        'net_pay',          'Pelunasan hutang gaji'),
 ('PAYROLL_PEMBAYARAN',     2,'K',NULL,       'BANK_ACCOUNT',              'net_pay',          'Transfer gaji dari bank'),
 ('PAJAK_SETOR',            1,'D',NULL,       'TAX_ACCOUNT',               'amount',           'Pelunasan hutang pajak'),
 ('PAJAK_SETOR',            2,'K',NULL,       'BANK_ACCOUNT',              'amount',           'Pengeluaran bank'),
 ('BANK_BIAYA',             1,'D','5.4.15',   NULL,                        'amount',           'Biaya administrasi bank'),
 ('BANK_BIAYA',             2,'K',NULL,       'BANK_ACCOUNT',              'amount',           'Pengeluaran bank'),
 ('BANK_BUNGA',             1,'D',NULL,       'BANK_ACCOUNT',              'amount',           'Bunga diterima'),
 ('BANK_BUNGA',             2,'K','4.5.01',   NULL,                        'amount',           'Pendapatan bunga bank')
) AS v(rule_code, ord, side, acc_code, resolver, amount_key, descr)
JOIN auto_journal_rules r ON r.rule_code = v.rule_code
LEFT JOIN coa_accounts a ON a.code = v.acc_code;

-- Baris pendapatan/beban memakai cost center dari payload transaksi
UPDATE auto_journal_rule_lines l
SET cost_center_source = 'PAYLOAD'
FROM coa_accounts a
WHERE a.id = l.account_id AND a.requires_cost_center;
UPDATE auto_journal_rule_lines SET cost_center_source = 'PAYLOAD'
WHERE account_resolver IN ('REVENUE_BY_TARIFF_GROUP','DEPRECIATION_EXPENSE');

-- Hubungkan kelompok tarif ke akun pendapatan setelah master tarif di-seed (lihat 000020)
-- Kategori aset -> akun COA
INSERT INTO asset_categories (code, name, useful_life_months, asset_coa_id, accumulated_coa_id, expense_coa_id, is_medical_device)
SELECT v.code, v.name, v.life, a.id, ac.id, ex.id, v.is_med
FROM (VALUES
 ('GEDUNG',   'Gedung dan Bangunan',          240, '1.2.02','1.2.12', TRUE,  FALSE),
 ('ALKES',    'Peralatan Medis',               96, '1.2.03','1.2.13', TRUE,  TRUE),
 ('NONMEDIS', 'Peralatan Non-Medis',           96, '1.2.04','1.2.14', TRUE,  FALSE),
 ('KENDARAAN','Kendaraan dan Ambulans',        96, '1.2.05','1.2.15', TRUE,  FALSE),
 ('INVENTARIS','Inventaris Kantor',            48, '1.2.06','1.2.16', TRUE,  FALSE),
 ('SOFTWARE', 'Perangkat Lunak SIMRS',         48, '1.3.01','1.3.11', TRUE,  FALSE)
) AS v(code, name, life, asset_code, accum_code, flag, is_med)
JOIN coa_accounts a  ON a.code = v.asset_code
JOIN coa_accounts ac ON ac.code = v.accum_code
JOIN coa_accounts ex ON ex.code = '5.4.10';

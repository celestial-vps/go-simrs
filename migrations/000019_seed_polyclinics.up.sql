-- =============================================================================
-- 000019 : Seed seluruh Poliklinik (Spesialis Dasar, Penunjang & Organ, Bedah Lanjutan,
--          Khusus & Terpadu) + subspesialis + template asesmen dinamis per poli
-- Kode bpjs_poli_code mengikuti referensi poli HFIS BPJS yang umum dipakai; WAJIB diverifikasi
-- terhadap referensi poli pada akun bridging RS sebelum produksi (NULL = belum dipetakan).
-- =============================================================================

INSERT INTO polyclinics (code, name, category, bpjs_poli_code, bpjs_poli_name, assessment_template_code, is_executive, queue_cluster, avg_service_minutes)
VALUES
 -- Spesialis Dasar
 ('POL-INT','Penyakit Dalam',                          'SPESIALIS_DASAR','INT','PENYAKIT DALAM','ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',15),
 ('POL-BDU','Bedah Umum',                              'SPESIALIS_DASAR','BED','BEDAH','STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',15),
 ('POL-ANK','Kesehatan Anak',                          'SPESIALIS_DASAR','ANA','ANAK','ASESMEN_ANAK_TUMBUH_KEMBANG',FALSE,'POLI_REGULER',20),
 ('POL-OBG','Kebidanan dan Kandungan (Obgyn)',         'SPESIALIS_DASAR','OBG','KEBIDANAN DAN KANDUNGAN','ASESMEN_OBGYN',FALSE,'POLI_REGULER',20),
 -- Spesialis Penunjang & Organ
 ('POL-KLT','Kulit dan Kelamin (Dermatologi & Venereologi)','SPESIALIS_PENUNJANG','KLT','KULIT DAN KELAMIN','STATUS_LOKALIS_KULIT',FALSE,'POLI_REGULER',15),
 ('POL-THT','THT-KL',                                  'SPESIALIS_PENUNJANG','THT','THT-KL','ENDOSKOPI_THT',FALSE,'POLI_REGULER',15),
 ('POL-MAT','Mata (Oftalmologi)',                      'SPESIALIS_PENUNJANG','MAT','MATA','REFRAKSI_MATA',FALSE,'POLI_REGULER',15),
 ('POL-SAR','Saraf (Neurologi)',                       'SPESIALIS_PENUNJANG','SAR','SARAF','ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',20),
 ('POL-JAN','Jantung dan Pembuluh Darah (Kardiologi)', 'SPESIALIS_PENUNJANG','JAN','JANTUNG','ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',20),
 ('POL-PAR','Paru dan Pernapasan (Pulmonologi)',       'SPESIALIS_PENUNJANG','PAR','PARU','ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',15),
 ('POL-JIW','Jiwa (Psikiatri)',                        'SPESIALIS_PENUNJANG','JIW','JIWA','ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',30),
 ('POL-GIG','Gigi dan Mulut',                          'SPESIALIS_PENUNJANG','GIG','GIGI DAN MULUT','ODONTOGRAM',FALSE,'POLI_REGULER',30),
 -- Spesialis Bedah Lanjutan
 ('POL-BSY','Bedah Saraf',                             'BEDAH_LANJUTAN','BSY','BEDAH SARAF','STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 ('POL-ORT','Bedah Ortopedi dan Traumatologi',         'BEDAH_LANJUTAN','ORT','ORTHOPEDI','STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 ('POL-URO','Bedah Urologi',                           'BEDAH_LANJUTAN','URO','UROLOGI','STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 ('POL-BPL','Bedah Plastik Rekonstruksi dan Estetika', 'BEDAH_LANJUTAN','BDP','BEDAH PLASTIK','STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 ('POL-BTK','Bedah Toraks Kardiak dan Vaskular (BTKV)','BEDAH_LANJUTAN','BTK','BEDAH TORAKS KARDIOVASKULAR','STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 ('POL-BDA','Bedah Anak',                              'BEDAH_LANJUTAN','BDA','BEDAH ANAK','STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 ('POL-BON','Bedah Onkologi',                          'BEDAH_LANJUTAN',NULL,NULL,'STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 ('POL-BDG','Bedah Digestif',                          'BEDAH_LANJUTAN',NULL,NULL,'STATUS_LOKALIS_BEDAH',FALSE,'POLI_REGULER',20),
 -- Poli Khusus & Terpadu
 ('POL-GER','Geriatri',                                'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_GERIATRI',FALSE,'POLI_REGULER',30),
 ('POL-GIZ','Gizi Klinik',                             'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',30),
 ('POL-AKU','Akupunktur Medik',                        'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',30),
 ('POL-KOR','Kedokteran Olahraga',                     'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',30),
 ('POL-AND','Andrologi',                               'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',20),
 ('POL-OKU','Kedokteran Okupasi',                      'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',30),
 ('POL-NYE','Poli Nyeri (Pain Clinic)',                'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_NYERI',FALSE,'POLI_REGULER',30),
 ('POL-VCT','Poli VCT/HIV',                            'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',30),
 ('POL-TBD','Poli TB-DOTS',                            'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',FALSE,'POLI_REGULER',20),
 ('POL-EKS','Poli Eksekutif / Paviliun',               'KHUSUS_TERPADU',NULL,NULL,'ASESMEN_DOKTER_UMUM',TRUE, 'EKSEKUTIF',30);

-- Subspesialis (anak dari poli induk)
INSERT INTO polyclinics (code, name, category, parent_id, is_subspecialist, assessment_template_code, queue_cluster, avg_service_minutes)
SELECT v.code, v.name, p.category, p.id, TRUE, v.template, 'SUBSPESIALIS', v.minutes
FROM (VALUES
 ('POL-INT-END','Endokrin, Metabolik dan Diabetes',          'POL-INT','ASESMEN_DOKTER_UMUM',20),
 ('POL-INT-GHP','Ginjal dan Hipertensi',                     'POL-INT','ASESMEN_DOKTER_UMUM',20),
 ('POL-INT-KGEH','Gastroenterohepatologi (KGEH)',            'POL-INT','ASESMEN_DOKTER_UMUM',20),
 ('POL-INT-HOM','Hematologi dan Onkologi Medik',             'POL-INT','ASESMEN_DOKTER_UMUM',20),
 ('POL-INT-REU','Reumatologi',                               'POL-INT','ASESMEN_DOKTER_UMUM',20),
 ('POL-INT-ALI','Alergi dan Imunologi',                      'POL-INT','ASESMEN_DOKTER_UMUM',20),
 ('POL-INT-TRI','Tropik dan Penyakit Infeksi',               'POL-INT','ASESMEN_DOKTER_UMUM',20),
 ('POL-GIG-KON','Gigi: Konservasi Gigi',                     'POL-GIG','ODONTOGRAM',30),
 ('POL-GIG-BM', 'Gigi: Bedah Mulut',                         'POL-GIG','ODONTOGRAM',30),
 ('POL-GIG-ORT','Gigi: Ortodonsia',                          'POL-GIG','ODONTOGRAM',30),
 ('POL-GIG-PER','Gigi: Periodonsia',                         'POL-GIG','ODONTOGRAM',30),
 ('POL-GIG-PRO','Gigi: Prostodonsia',                        'POL-GIG','ODONTOGRAM',30),
 ('POL-GIG-PED','Gigi: Pedodonsia (Gigi Anak)',              'POL-GIG','ODONTOGRAM',30)
) AS v(code, name, parent_code, template, minutes)
JOIN polyclinics p ON p.code = v.parent_code;

-- ------------------------- Template asesmen dinamis -------------------------
INSERT INTO assessment_templates (code, name, specialty, assessor_type, form_schema) VALUES
('ASESMEN_PERAWAT_AWAL','Asesmen Awal Keperawatan Rawat Jalan','UMUM','PERAWAT','{
  "sections":[
   {"key":"keluhan","title":"Keluhan & Riwayat","fields":[
     {"name":"keluhan_utama","label":"Keluhan utama","type":"textarea","required":true},
     {"name":"riwayat_penyakit_sekarang","label":"Riwayat penyakit sekarang","type":"textarea"},
     {"name":"riwayat_penyakit_dahulu","label":"Riwayat penyakit dahulu","type":"textarea"},
     {"name":"riwayat_alergi","label":"Riwayat alergi","type":"textarea"},
     {"name":"obat_dikonsumsi","label":"Obat yang sedang dikonsumsi","type":"textarea"}]},
   {"key":"skrining","title":"Skrining","fields":[
     {"name":"nyeri_nrs","label":"Skala nyeri (NRS 0-10)","type":"number","min":0,"max":10},
     {"name":"risiko_jatuh","label":"Risiko jatuh","type":"select","options":["Rendah","Sedang","Tinggi"]},
     {"name":"skrining_gizi","label":"Skrining gizi (MST)","type":"number","min":0,"max":5},
     {"name":"status_fungsional","label":"Status fungsional (Barthel)","type":"number","min":0,"max":100},
     {"name":"status_psikososial","label":"Status psikologis","type":"select","options":["Tenang","Cemas","Takut","Marah","Depresi","Kecenderungan bunuh diri"]}]}
  ]}'),
('ASESMEN_DOKTER_UMUM','Asesmen Medis Rawat Jalan (Umum)','UMUM','DOKTER','{
  "sections":[
   {"key":"anamnesis","title":"Anamnesis","fields":[
     {"name":"keluhan_utama","label":"Keluhan utama","type":"textarea","required":true},
     {"name":"rps","label":"Riwayat penyakit sekarang","type":"textarea"},
     {"name":"rpd","label":"Riwayat penyakit dahulu","type":"textarea"},
     {"name":"rpk","label":"Riwayat penyakit keluarga","type":"textarea"}]},
   {"key":"fisik","title":"Pemeriksaan Fisik","fields":[
     {"name":"keadaan_umum","label":"Keadaan umum","type":"text"},
     {"name":"kepala_leher","label":"Kepala & leher","type":"textarea"},
     {"name":"thorax","label":"Thorax (jantung, paru)","type":"textarea"},
     {"name":"abdomen","label":"Abdomen","type":"textarea"},
     {"name":"ekstremitas","label":"Ekstremitas","type":"textarea"}]},
   {"key":"rencana","title":"Rencana","fields":[
     {"name":"diagnosis_kerja","label":"Diagnosis kerja (ICD-10)","type":"icd10","required":true},
     {"name":"rencana_terapi","label":"Rencana terapi","type":"textarea"},
     {"name":"edukasi","label":"Edukasi","type":"textarea"}]}
  ]}'),
('STATUS_LOKALIS_KULIT','Status Dermatologikus (Status Lokalis Kulit)','KULIT','DOKTER','{
  "sections":[
   {"key":"lesi","title":"Status Dermatologikus","fields":[
     {"name":"lokasi","label":"Lokasi lesi","type":"bodymap","required":true},
     {"name":"efloresensi_primer","label":"Efloresensi primer","type":"multiselect","options":["Makula","Papula","Plak","Nodus","Vesikel","Bula","Pustul","Urtika","Tumor"]},
     {"name":"efloresensi_sekunder","label":"Efloresensi sekunder","type":"multiselect","options":["Skuama","Krusta","Erosi","Ekskoriasi","Ulkus","Likenifikasi","Atrofi","Sikatriks"]},
     {"name":"ukuran","label":"Ukuran","type":"text"},
     {"name":"konfigurasi","label":"Konfigurasi/distribusi","type":"text"},
     {"name":"gejala_subjektif","label":"Gejala subjektif","type":"multiselect","options":["Gatal","Nyeri","Panas","Kesemutan","Tidak ada"]}]},
   {"key":"penunjang","title":"Pemeriksaan Khusus","fields":[
     {"name":"kerokan_koh","label":"Kerokan KOH","type":"text"},
     {"name":"wood_lamp","label":"Wood lamp","type":"text"},
     {"name":"dermoskopi","label":"Dermoskopi","type":"textarea"},
     {"name":"foto_klinis","label":"Foto klinis","type":"file"}]}
  ]}'),
('STATUS_LOKALIS_BEDAH','Status Lokalis Bedah','BEDAH','DOKTER','{
  "sections":[
   {"key":"lokalis","title":"Status Lokalis","fields":[
     {"name":"regio","label":"Regio/lokasi","type":"bodymap","required":true},
     {"name":"inspeksi","label":"Inspeksi (look)","type":"textarea"},
     {"name":"palpasi","label":"Palpasi (feel)","type":"textarea"},
     {"name":"gerak","label":"Pergerakan (move)","type":"textarea"},
     {"name":"ukuran_massa","label":"Ukuran massa/luka","type":"text"},
     {"name":"neurovaskular","label":"Status neurovaskular distal","type":"textarea"}]},
   {"key":"rencana_operasi","title":"Rencana Tindakan","fields":[
     {"name":"indikasi","label":"Indikasi operasi","type":"textarea"},
     {"name":"risiko_asa","label":"Klasifikasi ASA","type":"select","options":["I","II","III","IV","V"]},
     {"name":"rencana_tindakan","label":"Rencana tindakan","type":"textarea"}]}
  ]}'),
('ODONTOGRAM','Odontogram dan Asesmen Gigi','GIGI','DOKTER','{
  "sections":[
   {"key":"odontogram","title":"Odontogram (notasi FDI)","fields":[
     {"name":"odontogram","label":"Peta gigi","type":"odontogram","required":true,"notation":"FDI","teeth":{"permanent":[11,12,13,14,15,16,17,18,21,22,23,24,25,26,27,28,31,32,33,34,35,36,37,38,41,42,43,44,45,46,47,48],"deciduous":[51,52,53,54,55,61,62,63,64,65,71,72,73,74,75,81,82,83,84,85]},
      "surfaces":["M","D","O","B","L","P","I"],
      "conditions":["sound","caries","filling","missing","crown","rct","bridge","implant","impacted","fracture","root_remnant","erupting"]},
     {"name":"oklusi","label":"Oklusi","type":"select","options":["Normal","Cross bite","Deep bite","Open bite"]},
     {"name":"torus_palatinus","label":"Torus palatinus","type":"select","options":["Tidak ada","Kecil","Sedang","Besar"]},
     {"name":"gingiva","label":"Kondisi gingiva","type":"textarea"},
     {"name":"dmft","label":"Indeks DMF-T","type":"number","min":0,"max":32}]}
  ]}'),
('REFRAKSI_MATA','Refraksi dan Pemeriksaan Mata','MATA','DOKTER','{
  "sections":[
   {"key":"visus","title":"Visus & Refraksi","fields":[
     {"name":"visus_od","label":"Visus OD","type":"text","required":true},
     {"name":"visus_os","label":"Visus OS","type":"text","required":true},
     {"name":"refraksi","label":"Resep kacamata (OD/OS)","type":"refraction","fields":["sphere","cylinder","axis","add","visus","pd"]},
     {"name":"tio","label":"Tekanan intraokular (mmHg) OD/OS","type":"text"},
     {"name":"buta_warna","label":"Tes buta warna","type":"select","options":["Normal","Parsial","Total"]}]},
   {"key":"segmen","title":"Segmen Anterior/Posterior","fields":[
     {"name":"slit_lamp","label":"Slit lamp","type":"textarea"},
     {"name":"funduskopi","label":"Funduskopi","type":"textarea"},
     {"name":"gambar_mata","label":"Sketsa/gambar mata","type":"drawing"}]}
  ]}'),
('ENDOSKOPI_THT','Pemeriksaan THT dan Endoskopi','THT','DOKTER','{
  "sections":[
   {"key":"tht","title":"Status THT","fields":[
     {"name":"telinga","label":"Telinga (AD/AS)","type":"textarea"},
     {"name":"hidung","label":"Hidung (rinoskopi anterior)","type":"textarea"},
     {"name":"tenggorok","label":"Tenggorok/faring","type":"textarea"},
     {"name":"laring","label":"Laring","type":"textarea"}]},
   {"key":"endoskopi","title":"Nasoendoskopi/Otoendoskopi","fields":[
     {"name":"jenis_endoskopi","label":"Jenis endoskopi","type":"select","options":["Nasoendoskopi","Otoendoskopi","Laringoskopi fleksibel"]},
     {"name":"temuan_endoskopi","label":"Temuan","type":"textarea"},
     {"name":"gambar_endoskopi","label":"Tangkapan gambar endoskopi","type":"file","multiple":true,"category":"ENDOSCOPY_IMAGE"},
     {"name":"audiometri","label":"Hasil audiometri/timpanometri","type":"file"}]}
  ]}'),
('ASESMEN_ANAK_TUMBUH_KEMBANG','Asesmen Anak dan Kurva Pertumbuhan','ANAK','DOKTER','{
  "sections":[
   {"key":"tumbuh","title":"Antropometri","fields":[
     {"name":"pertumbuhan","label":"Kurva pertumbuhan","type":"growth_chart","standards":["WHO","CDC"],"measures":["weight","length_height","head_circumference","bmi"]},
     {"name":"status_gizi","label":"Status gizi (z-score)","type":"text"}]},
   {"key":"riwayat","title":"Riwayat Perinatal & Imunisasi","fields":[
     {"name":"riwayat_kelahiran","label":"Riwayat kelahiran","type":"textarea"},
     {"name":"imunisasi","label":"Status imunisasi","type":"multiselect","options":["HB0","BCG","Polio","DPT-HB-Hib","Campak/MR","PCV","Rotavirus","Influenza","Tifoid","Varisela","Hepatitis A","HPV"]},
     {"name":"perkembangan","label":"Skrining perkembangan (KPSP/DDST)","type":"textarea"}]}
  ]}'),
('ASESMEN_OBGYN','Asesmen Obstetri dan Ginekologi','OBGYN','DOKTER','{
  "sections":[
   {"key":"obstetri","title":"Riwayat Obstetri","fields":[
     {"name":"gpa","label":"G/P/A","type":"text","required":true},
     {"name":"hpht","label":"HPHT","type":"date"},
     {"name":"hpl","label":"Taksiran persalinan","type":"date"},
     {"name":"usia_kehamilan","label":"Usia kehamilan (minggu)","type":"number"},
     {"name":"tfu","label":"Tinggi fundus uteri (cm)","type":"number"},
     {"name":"djj","label":"DJJ (x/menit)","type":"number"},
     {"name":"presentasi","label":"Presentasi janin","type":"select","options":["Kepala","Sungsang","Lintang"]}]},
   {"key":"ginekologi","title":"Ginekologi","fields":[
     {"name":"siklus_haid","label":"Siklus haid","type":"text"},
     {"name":"kontrasepsi","label":"Kontrasepsi","type":"text"},
     {"name":"usg","label":"Hasil USG","type":"textarea"}]}
  ]}'),
('PARTOGRAF','Partograf (WHO)','OBGYN','BIDAN','{
  "sections":[
   {"key":"partograf","title":"Partograf","fields":[
     {"name":"entries","label":"Observasi persalinan","type":"partograph","interval_minutes":30,
      "charts":["djj","air_ketuban","molase","pembukaan_serviks","penurunan_kepala","kontraksi","oksitosin","obat_cairan_iv","nadi_td","suhu","urin"],
      "alert_line_start_cm":4,"action_line_offset_hours":4}]}
  ]}'),
('ASESMEN_GERIATRI','Asesmen Geriatri Paripurna (CGA)','GERIATRI','DOKTER','{
  "sections":[
   {"key":"cga","title":"Comprehensive Geriatric Assessment","fields":[
     {"name":"adl_barthel","label":"ADL (Barthel Index)","type":"number","min":0,"max":100},
     {"name":"iadl","label":"IADL (Lawton)","type":"number","min":0,"max":8},
     {"name":"kognitif_mmse","label":"Kognitif (MMSE/MoCA-INA)","type":"number","min":0,"max":30},
     {"name":"depresi_gds","label":"Depresi (GDS-15)","type":"number","min":0,"max":15},
     {"name":"risiko_jatuh","label":"Risiko jatuh (Morse/TUG)","type":"text"},
     {"name":"polifarmasi","label":"Polifarmasi (jumlah obat)","type":"number"},
     {"name":"nutrisi_mna","label":"Nutrisi (MNA)","type":"number","min":0,"max":30}]}
  ]}'),
('ASESMEN_NYERI','Asesmen Nyeri Komprehensif','NYERI','DOKTER','{
  "sections":[
   {"key":"nyeri","title":"Karakter Nyeri","fields":[
     {"name":"lokasi","label":"Lokasi nyeri","type":"bodymap"},
     {"name":"onset","label":"Onset & durasi","type":"text"},
     {"name":"nrs","label":"NRS (0-10)","type":"number","min":0,"max":10},
     {"name":"kualitas","label":"Kualitas nyeri","type":"multiselect","options":["Tertusuk","Terbakar","Berdenyut","Kram","Tumpul","Menjalar"]},
     {"name":"neuropatik","label":"Skrining neuropatik (DN4)","type":"number","min":0,"max":10},
     {"name":"faktor_pemberat","label":"Faktor memperberat/meringankan","type":"textarea"},
     {"name":"terapi_sebelumnya","label":"Terapi sebelumnya","type":"textarea"}]}
  ]}');

-- Menautkan template ke poli (template berdasarkan kode; poli menyimpan assessment_template_code)
UPDATE assessment_templates t SET polyclinic_id = p.id
FROM polyclinics p
WHERE p.assessment_template_code = t.code AND p.code IN ('POL-KLT','POL-THT','POL-MAT','POL-GIG','POL-ANK','POL-OBG','POL-GER','POL-NYE')
  AND t.code IN ('STATUS_LOKALIS_KULIT','ENDOSKOPI_THT','REFRAKSI_MATA','ODONTOGRAM','ASESMEN_ANAK_TUMBUH_KEMBANG','ASESMEN_OBGYN','ASESMEN_GERIATRI','ASESMEN_NYERI');

package patient

import "time"

// ListQuery adalah filter daftar pasien.
type ListQuery struct {
	Search    string // nama / No. RM / NIK / No. BPJS / telepon
	BirthDate *time.Time
	Gender    string
	Status    string
	Page      int
	PerPage   int
	SortBy    string
	SortDir   string
}

// PatientRequest dipakai untuk create maupun update pasien.
type PatientRequest struct {
	MedicalRecordNo  *string `json:"medical_record_no" binding:"omitempty,min=3,max=20"` // kosong = otomatis
	NIK              *string `json:"nik" binding:"omitempty,len=16,numeric"`
	BPJSCardNo       *string `json:"bpjs_card_no" binding:"omitempty,len=13,numeric"`
	IHSPatientID     *string `json:"ihs_patient_id" binding:"omitempty,max=64"`
	FullName         string  `json:"full_name" binding:"required,min=2,max=200"`
	Gender           string  `json:"gender" binding:"required,oneof=L P"`
	BirthPlace       *string `json:"birth_place" binding:"omitempty,max=100"`
	BirthDate        string  `json:"birth_date" binding:"required"`
	BloodType        *string `json:"blood_type" binding:"omitempty,oneof=A B AB O"`
	Rhesus           *string `json:"rhesus" binding:"omitempty,oneof=+ -"`
	Religion         *string `json:"religion" binding:"omitempty,max=30"`
	MaritalStatus    *string `json:"marital_status" binding:"omitempty,max=20"`
	Education        *string `json:"education" binding:"omitempty,max=40"`
	Occupation       *string `json:"occupation" binding:"omitempty,max=80"`
	Nationality      *string `json:"nationality" binding:"omitempty,max=40"`
	MotherName       *string `json:"mother_name" binding:"omitempty,max=150"`
	Address          *string `json:"address"`
	RT               *string `json:"rt" binding:"omitempty,max=5"`
	RW               *string `json:"rw" binding:"omitempty,max=5"`
	VillageName      *string `json:"village_name" binding:"omitempty,max=100"`
	DistrictName     *string `json:"district_name" binding:"omitempty,max=100"`
	CityName         *string `json:"city_name" binding:"omitempty,max=100"`
	ProvinceName     *string `json:"province_name" binding:"omitempty,max=100"`
	PostalCode       *string `json:"postal_code" binding:"omitempty,max=10"`
	Phone            *string `json:"phone" binding:"omitempty,max=30"`
	WhatsappNo       *string `json:"whatsapp_no" binding:"omitempty,max=30"`
	Email            *string `json:"email" binding:"omitempty,email,max=100"`
	GuardianName     *string `json:"guardian_name" binding:"omitempty,max=150"`
	GuardianRelation *string `json:"guardian_relation" binding:"omitempty,max=40"`
	GuardianPhone    *string `json:"guardian_phone" binding:"omitempty,max=30"`
	AllergySummary   *string `json:"allergy_summary"`
	RFIDTag          *string `json:"rfid_tag" binding:"omitempty,max=60"`
	IsVIP            bool    `json:"is_vip"`
	// Tetap simpan walau sistem menemukan kandidat duplikat.
	IgnoreDuplicates bool `json:"ignore_duplicates"`
}

// DeceasedRequest menandai pasien meninggal.
type DeceasedRequest struct {
	DeceasedAt string `json:"deceased_at" binding:"required"` // RFC3339 atau YYYY-MM-DDTHH:MM
}

// PatientResponse adalah representasi pasien.
type PatientResponse struct {
	ID               int64      `json:"id"`
	MedicalRecordNo  string     `json:"medical_record_no"`
	NIK              *string    `json:"nik"`
	BPJSCardNo       *string    `json:"bpjs_card_no"`
	IHSPatientID     *string    `json:"ihs_patient_id"`
	FullName         string     `json:"full_name"`
	Gender           string     `json:"gender"`
	BirthPlace       *string    `json:"birth_place"`
	BirthDate        string     `json:"birth_date"`
	Age              string     `json:"age"`
	AgeYears         int        `json:"age_years"`
	BloodType        *string    `json:"blood_type"`
	Rhesus           *string    `json:"rhesus"`
	Religion         *string    `json:"religion"`
	MaritalStatus    *string    `json:"marital_status"`
	Education        *string    `json:"education"`
	Occupation       *string    `json:"occupation"`
	Nationality      string     `json:"nationality"`
	MotherName       *string    `json:"mother_name"`
	Address          *string    `json:"address"`
	RT               *string    `json:"rt"`
	RW               *string    `json:"rw"`
	VillageName      *string    `json:"village_name"`
	DistrictName     *string    `json:"district_name"`
	CityName         *string    `json:"city_name"`
	ProvinceName     *string    `json:"province_name"`
	PostalCode       *string    `json:"postal_code"`
	Phone            *string    `json:"phone"`
	WhatsappNo       *string    `json:"whatsapp_no"`
	Email            *string    `json:"email"`
	GuardianName     *string    `json:"guardian_name"`
	GuardianRelation *string    `json:"guardian_relation"`
	GuardianPhone    *string    `json:"guardian_phone"`
	AllergySummary   *string    `json:"allergy_summary"`
	BarcodeValue     *string    `json:"barcode_value"`
	RFIDTag          *string    `json:"rfid_tag"`
	IsVIP            bool       `json:"is_vip"`
	IsDeceased       bool       `json:"is_deceased"`
	DeceasedAt       *time.Time `json:"deceased_at"`
	Status           string     `json:"status"`
	MergedIntoID     *int64     `json:"merged_into_id"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// DuplicateCheckRequest mencari kemungkinan duplikat sebelum menyimpan pasien baru.
type DuplicateCheckRequest struct {
	ExceptID   int64   `json:"except_id"`
	FullName   string  `json:"full_name" binding:"required,min=2"`
	BirthDate  string  `json:"birth_date" binding:"required"`
	Gender     string  `json:"gender" binding:"omitempty,oneof=L P"`
	NIK        *string `json:"nik"`
	BPJSCardNo *string `json:"bpjs_card_no"`
	Phone      *string `json:"phone"`
}

// DuplicateMatch adalah satu pasien yang mirip.
type DuplicateMatch struct {
	Patient    PatientResponse `json:"patient"`
	Similarity float64         `json:"similarity"`
	Reasons    []string        `json:"reasons"`
}

// DuplicateCheckResponse berisi kandidat duplikat dan peringatan konsistensi NIK.
type DuplicateCheckResponse struct {
	Matches  []DuplicateMatch `json:"matches"`
	Warnings []string         `json:"warnings"`
}

// CandidateResponse adalah kandidat duplikat hasil pemindaian.
type CandidateResponse struct {
	ID          int64           `json:"id"`
	PatientA    PatientResponse `json:"patient_a"`
	PatientB    PatientResponse `json:"patient_b"`
	Similarity  float64         `json:"similarity"`
	MatchReason *string         `json:"match_reason"`
	Status      string          `json:"status"`
	ReviewedAt  *time.Time      `json:"reviewed_at"`
	CreatedAt   time.Time       `json:"created_at"`
}

// CandidateStatusRequest memperbarui status kandidat (bukan duplikat / tunda).
type CandidateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=BUKAN_DUPLIKAT DITUNDA BARU"`
}

// ScanResult hasil pemindaian duplikat.
type ScanResult struct {
	NewCandidates int64 `json:"new_candidates"`
}

// MergeRequest melebur pasien sumber ke pasien tujuan.
type MergeRequest struct {
	SourcePatientID int64  `json:"source_patient_id" binding:"required,gt=0"`
	TargetPatientID int64  `json:"target_patient_id" binding:"required,gt=0"`
	Reason          string `json:"reason" binding:"required,min=5,max=255"`
	CandidateID     *int64 `json:"candidate_id"`
}

// MergeLogResponse adalah riwayat merge.
type MergeLogResponse struct {
	ID         int64            `json:"id"`
	Source     *PatientResponse `json:"source"`
	Target     *PatientResponse `json:"target"`
	Reason     *string          `json:"reason"`
	MovedCount map[string]int   `json:"moved_count"`
	MergedAt   time.Time        `json:"merged_at"`
	IsReverted bool             `json:"is_reverted"`
	RevertedAt *time.Time       `json:"reverted_at"`
}

// movedRecords adalah isi kolom moved_records (untuk pembatalan merge).
type movedRecords struct {
	Tables       map[string][]int64 `json:"tables"`        // "tabel.kolom" -> id baris yang dipindah
	CopiedFields map[string]*string `json:"copied_fields"` // nilai lama field target yang ditimpa dari sumber
	SourceStatus string             `json:"source_status"` // status pasien sumber sebelum merge
}

// StatusRequest mengubah status pasien (AKTIF/NONAKTIF). MERGED hanya diset lewat proses merge.
type StatusRequest struct {
	Status string `json:"status" binding:"required,oneof=AKTIF NONAKTIF"`
}

// InsuranceRequest dipakai untuk create/update penjamin pasien.
type InsuranceRequest struct {
	PayerID     int64   `json:"payer_id" binding:"required,gt=0"`
	CardNo      string  `json:"card_no" binding:"required,min=3,max=40"`
	PolicyNo    *string `json:"policy_no" binding:"omitempty,max=60"`
	MemberClass *string `json:"member_class" binding:"omitempty,max=10"`
	HolderName  *string `json:"holder_name" binding:"omitempty,max=150"`
	Relation    *string `json:"relation" binding:"omitempty,max=30"`
	ValidFrom   *string `json:"valid_from"`
	ValidTo     *string `json:"valid_to"`
	IsPrimary   bool    `json:"is_primary"`
	IsActive    *bool   `json:"is_active"`
}

// PayerBrief ringkasan penjamin.
type PayerBrief struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	PayerType string `json:"payer_type"`
}

// InsuranceResponse adalah penjamin pasien.
type InsuranceResponse struct {
	ID          int64       `json:"id"`
	Payer       *PayerBrief `json:"payer"`
	CardNo      string      `json:"card_no"`
	PolicyNo    *string     `json:"policy_no"`
	MemberClass *string     `json:"member_class"`
	HolderName  *string     `json:"holder_name"`
	Relation    *string     `json:"relation"`
	ValidFrom   *string     `json:"valid_from"`
	ValidTo     *string     `json:"valid_to"`
	IsPrimary   bool        `json:"is_primary"`
	IsActive    bool        `json:"is_active"`
	IsValid     bool        `json:"is_valid"`
}

// OCRParseRequest mem-parsing teks hasil OCR (dari pemindai/aplikasi OCR) menjadi field pasien.
type OCRParseRequest struct {
	DocType string `json:"doc_type" binding:"required,oneof=KTP KARTU_BPJS KARTU_ASURANSI KK PASPOR RUJUKAN"`
	RawText string `json:"raw_text" binding:"required,min=10,max=10000"`
}

// OCRParseResponse adalah field hasil parsing + tingkat keyakinan (persentase field yang terbaca).
type OCRParseResponse struct {
	Fields     map[string]string `json:"fields"`
	Confidence float64           `json:"confidence"`
	Missing    []string          `json:"missing"`
}

// OCRSaveRequest menyimpan dokumen OCR yang sudah diverifikasi petugas.
type OCRSaveRequest struct {
	DocType      string            `json:"doc_type" binding:"required,oneof=KTP KARTU_BPJS KARTU_ASURANSI KK PASPOR RUJUKAN"`
	AttachmentID *int64            `json:"attachment_id"`
	RawText      *string           `json:"raw_text"`
	Fields       map[string]string `json:"fields"`
	Confidence   *float64          `json:"confidence"`
}

// OCRDocumentResponse adalah dokumen OCR tersimpan.
type OCRDocumentResponse struct {
	ID         int64             `json:"id"`
	PatientID  *int64            `json:"patient_id"`
	DocType    string            `json:"doc_type"`
	FilePath   string            `json:"file_path"`
	Fields     map[string]string `json:"fields"`
	Confidence *float64          `json:"confidence"`
	Status     string            `json:"status"`
	CreatedAt  time.Time         `json:"created_at"`
}

// WristbandRequest mencetak gelang identitas.
type WristbandRequest struct {
	RegistrationID *int64  `json:"registration_id"`
	BandColor      string  `json:"band_color" binding:"required,oneof=PUTIH BIRU PINK MERAH KUNING UNGU HIJAU"`
	RFIDTag        *string `json:"rfid_tag" binding:"omitempty,max=60"`
}

// WristbandResponse berisi data cetak gelang (barcode Code128 dirender di frontend).
type WristbandResponse struct {
	ID              int64     `json:"id"`
	MedicalRecordNo string    `json:"medical_record_no"`
	FullName        string    `json:"full_name"`
	Gender          string    `json:"gender"`
	BirthDate       string    `json:"birth_date"`
	Age             string    `json:"age"`
	BarcodeValue    string    `json:"barcode_value"`
	RFIDTag         *string   `json:"rfid_tag"`
	BandColor       string    `json:"band_color"`
	BandMeaning     string    `json:"band_meaning"`
	AllergySummary  *string   `json:"allergy_summary"`
	PrintCount      int       `json:"print_count"`
	PrintedAt       time.Time `json:"printed_at"`
}

// VisitSummary ringkasan kunjungan pasien.
type VisitSummary struct {
	ID             int64     `json:"id"`
	RegistrationNo string    `json:"registration_no"`
	VisitType      string    `json:"visit_type"`
	RegistrationAt time.Time `json:"registration_at"`
	Polyclinic     *string   `json:"polyclinic"`
	Doctor         *string   `json:"doctor"`
	Payer          *string   `json:"payer"`
	Status         string    `json:"status"`
}

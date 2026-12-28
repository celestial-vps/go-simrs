package hris_employee

import "time"

// Batas hari peringatan default: izin yang habis kurang dari 6 bulan.
const DefaultExpiryWindowDays = 180

// Status kredensial hasil perhitungan.
const (
	CredStatusActive   = "AKTIF"
	CredStatusExpiring = "HAMPIR_HABIS"
	CredStatusExpired  = "KEDALUWARSA"
	CredStatusRevoked  = "DICABUT"
	CredStatusRenewal  = "DALAM_PERPANJANGAN"
)

// ListEmployeesQuery adalah filter daftar pegawai.
type ListEmployeesQuery struct {
	Search       string
	EmployeeType string
	Profession   string
	Status       string
	UnitID       int64
	DepartmentID int64
	DoctorsOnly  bool
	Page         int
	PerPage      int
	SortBy       string
	SortDir      string
}

// DoctorProfileInput adalah data profil dokter (wajib bila profesi dokter).
type DoctorProfileInput struct {
	BPJSDoctorCode     *string `json:"bpjs_doctor_code" binding:"omitempty,max=20"`
	IsDPJP             bool    `json:"is_dpjp"`
	IsConsultant       bool    `json:"is_consultant"`
	IsSurgeon          bool    `json:"is_surgeon"`
	IsAnesthesiologist bool    `json:"is_anesthesiologist"`
	IsRadiologist      bool    `json:"is_radiologist"`
	IsPathologist      bool    `json:"is_pathologist"`
	MainPolyclinicID   *int64  `json:"main_polyclinic_id"`
}

// EmployeeRequest dipakai untuk create maupun update pegawai.
type EmployeeRequest struct {
	EmployeeNo      string              `json:"employee_no" binding:"required,min=3,max=30"`
	FullName        string              `json:"full_name" binding:"required,min=2,max=150"`
	FrontTitle      *string             `json:"front_title" binding:"omitempty,max=40"`
	BackTitle       *string             `json:"back_title" binding:"omitempty,max=80"`
	NIK             *string             `json:"nik" binding:"omitempty,len=16,numeric"`
	Gender          string              `json:"gender" binding:"required,oneof=L P"`
	BirthPlace      *string             `json:"birth_place" binding:"omitempty,max=100"`
	BirthDate       *string             `json:"birth_date"`
	EmployeeType    string              `json:"employee_type" binding:"required,oneof=TETAP KONTRAK MITRA PPDS KOAS MAGANG HONORER"`
	Profession      string              `json:"profession" binding:"required"`
	Specialization  *string             `json:"specialization" binding:"omitempty,max=100"`
	PositionTitle   *string             `json:"position_title" binding:"omitempty,max=100"`
	UnitID          *int64              `json:"unit_id"`
	DepartmentID    *int64              `json:"department_id"`
	JoinDate        *string             `json:"join_date"`
	EndDate         *string             `json:"end_date"`
	MaritalStatus   *string             `json:"marital_status" binding:"omitempty,max=15"`
	PTKPStatus      string              `json:"ptkp_status" binding:"required,oneof=TK/0 TK/1 TK/2 TK/3 K/0 K/1 K/2 K/3"`
	NPWP            *string             `json:"npwp" binding:"omitempty,max=30"`
	BPJSKesNo       *string             `json:"bpjs_kes_no" binding:"omitempty,max=20"`
	BPJSTKNo        *string             `json:"bpjs_tk_no" binding:"omitempty,max=20"`
	BankName        *string             `json:"bank_name" binding:"omitempty,max=80"`
	BankAccountNo   *string             `json:"bank_account_no" binding:"omitempty,max=40"`
	BankAccountName *string             `json:"bank_account_name" binding:"omitempty,max=150"`
	Address         *string             `json:"address"`
	Phone           *string             `json:"phone" binding:"omitempty,max=30"`
	Email           *string             `json:"email" binding:"omitempty,email,max=100"`
	IHSPractitioner *string             `json:"ihs_practitioner_id" binding:"omitempty,max=64"`
	RFIDTag         *string             `json:"rfid_tag" binding:"omitempty,max=60"`
	Status          string              `json:"status" binding:"omitempty,oneof=AKTIF CUTI NONAKTIF RESIGN PENSIUN"`
	Doctor          *DoctorProfileInput `json:"doctor"`
}

// CredentialRequest dipakai untuk create maupun update kredensial.
type CredentialRequest struct {
	CredentialType string  `json:"credential_type" binding:"required,oneof=STR SIP SIK SIPA SIPP SIKTTK ACLS BTCLS BLS PPGD KEMOTERAPI LAINNYA"`
	CredentialNo   string  `json:"credential_no" binding:"required,min=3,max=80"`
	Issuer         *string `json:"issuer" binding:"omitempty,max=150"`
	IssuedDate     *string `json:"issued_date"`
	ExpiryDate     *string `json:"expiry_date"` // kosong = berlaku seumur hidup (mis. STR seumur hidup UU 17/2023)
	FilePath       *string `json:"file_path"`
	ReminderDays   *int    `json:"reminder_days" binding:"omitempty,min=1,max=730"`
	Status         string  `json:"status" binding:"omitempty,oneof=AKTIF DICABUT DALAM_PERPANJANGAN"`
	Notes          *string `json:"notes"`
}

// RefItem ringkasan referensi (unit, departemen, poli).
type RefItem struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// DoctorProfileResponse adalah profil dokter.
type DoctorProfileResponse struct {
	ID                 int64    `json:"id"`
	BPJSDoctorCode     *string  `json:"bpjs_doctor_code"`
	IsDPJP             bool     `json:"is_dpjp"`
	IsConsultant       bool     `json:"is_consultant"`
	IsSurgeon          bool     `json:"is_surgeon"`
	IsAnesthesiologist bool     `json:"is_anesthesiologist"`
	IsRadiologist      bool     `json:"is_radiologist"`
	IsPathologist      bool     `json:"is_pathologist"`
	MainPolyclinic     *RefItem `json:"main_polyclinic"`
}

// PracticeStatus menjelaskan apakah pegawai boleh praktik hari ini.
type PracticeStatus struct {
	RequiresLicense bool     `json:"requires_license"`
	CanPractice     bool     `json:"can_practice"`
	Reasons         []string `json:"reasons"`
	NearestExpiry   *string  `json:"nearest_expiry"`
	DaysRemaining   *int     `json:"days_remaining"`
}

// EmployeeResponse adalah representasi pegawai.
type EmployeeResponse struct {
	ID                int64                  `json:"id"`
	EmployeeNo        string                 `json:"employee_no"`
	FullName          string                 `json:"full_name"`
	DisplayName       string                 `json:"display_name"`
	FrontTitle        *string                `json:"front_title"`
	BackTitle         *string                `json:"back_title"`
	NIK               *string                `json:"nik"`
	Gender            string                 `json:"gender"`
	BirthPlace        *string                `json:"birth_place"`
	BirthDate         *string                `json:"birth_date"`
	EmployeeType      string                 `json:"employee_type"`
	Profession        string                 `json:"profession"`
	Specialization    *string                `json:"specialization"`
	PositionTitle     *string                `json:"position_title"`
	Unit              *RefItem               `json:"unit"`
	Department        *RefItem               `json:"department"`
	JoinDate          *string                `json:"join_date"`
	EndDate           *string                `json:"end_date"`
	MaritalStatus     *string                `json:"marital_status"`
	PTKPStatus        string                 `json:"ptkp_status"`
	NPWP              *string                `json:"npwp"`
	BPJSKesNo         *string                `json:"bpjs_kes_no"`
	BPJSTKNo          *string                `json:"bpjs_tk_no"`
	BankName          *string                `json:"bank_name"`
	BankAccountNo     *string                `json:"bank_account_no"`
	BankAccountName   *string                `json:"bank_account_name"`
	Address           *string                `json:"address"`
	Phone             *string                `json:"phone"`
	Email             *string                `json:"email"`
	IHSPractitionerID *string                `json:"ihs_practitioner_id"`
	RFIDTag           *string                `json:"rfid_tag"`
	Status            string                 `json:"status"`
	Doctor            *DoctorProfileResponse `json:"doctor"`
	Practice          *PracticeStatus        `json:"practice,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

// CredentialResponse adalah representasi kredensial + status terhitung.
type CredentialResponse struct {
	ID             int64   `json:"id"`
	EmployeeID     int64   `json:"employee_id"`
	EmployeeName   string  `json:"employee_name,omitempty"`
	EmployeeNo     string  `json:"employee_no,omitempty"`
	Profession     string  `json:"profession,omitempty"`
	CredentialType string  `json:"credential_type"`
	CredentialNo   string  `json:"credential_no"`
	Issuer         *string `json:"issuer"`
	IssuedDate     *string `json:"issued_date"`
	ExpiryDate     *string `json:"expiry_date"`
	FilePath       *string `json:"file_path"`
	ReminderDays   int     `json:"reminder_days"`
	StoredStatus   string  `json:"stored_status"`
	ComputedStatus string  `json:"computed_status"`
	DaysRemaining  *int    `json:"days_remaining"`
	BlocksPractice bool    `json:"blocks_practice"`
	Notes          *string `json:"notes"`
}

// ExpiryQuery adalah filter endpoint peringatan izin.
type ExpiryQuery struct {
	WithinDays     int
	CredentialType string
	IncludeExpired bool
	UnitID         int64
	Page           int
	PerPage        int
}

// ExpirySummary ringkasan jumlah izin per status.
type ExpirySummary struct {
	Expired   int64 `json:"expired"`
	Within30  int64 `json:"within_30_days"`
	Within90  int64 `json:"within_90_days"`
	Within180 int64 `json:"within_180_days"`
}

// ExpiryCheckResult hasil job pengecekan izin kedaluwarsa.
type ExpiryCheckResult struct {
	BlockedSchedules int   `json:"blocked_schedules"`
	ExpiredMarked    int64 `json:"expired_marked"`
}

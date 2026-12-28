// Package hris_employee mengelola data pegawai (tetap, kontrak, dokter mitra, PPDS/Koas),
// profil dokter, dan kredensial klinis (STR/SIP/SIK) beserta pengecekan masa berlaku.
package hris_employee

import (
	"time"

	"gorm.io/gorm"
)

// Employee memetakan tabel employees.
type Employee struct {
	ID                int64          `gorm:"primaryKey"`
	EmployeeNo        string         `gorm:"column:employee_no"`
	FullName          string         `gorm:"column:full_name"`
	FrontTitle        *string        `gorm:"column:front_title"`
	BackTitle         *string        `gorm:"column:back_title"`
	NIK               *string        `gorm:"column:nik"`
	Gender            string         `gorm:"column:gender"`
	BirthPlace        *string        `gorm:"column:birth_place"`
	BirthDate         *time.Time     `gorm:"column:birth_date;type:date"`
	EmployeeType      string         `gorm:"column:employee_type"`
	Profession        string         `gorm:"column:profession"`
	Specialization    *string        `gorm:"column:specialization"`
	PositionTitle     *string        `gorm:"column:position_title"`
	UnitID            *int64         `gorm:"column:unit_id"`
	DepartmentID      *int64         `gorm:"column:department_id"`
	JoinDate          *time.Time     `gorm:"column:join_date;type:date"`
	EndDate           *time.Time     `gorm:"column:end_date;type:date"`
	MaritalStatus     *string        `gorm:"column:marital_status"`
	PTKPStatus        string         `gorm:"column:ptkp_status"`
	NPWP              *string        `gorm:"column:npwp"`
	BPJSKesNo         *string        `gorm:"column:bpjs_kes_no"`
	BPJSTKNo          *string        `gorm:"column:bpjs_tk_no"`
	BankName          *string        `gorm:"column:bank_name"`
	BankAccountNo     *string        `gorm:"column:bank_account_no"`
	BankAccountName   *string        `gorm:"column:bank_account_name"`
	Address           *string        `gorm:"column:address"`
	Phone             *string        `gorm:"column:phone"`
	Email             *string        `gorm:"column:email"`
	PhotoURL          *string        `gorm:"column:photo_url"`
	IHSPractitionerID *string        `gorm:"column:ihs_practitioner_id"`
	RFIDTag           *string        `gorm:"column:rfid_tag"`
	Status            string         `gorm:"column:status"`
	CreatedAt         time.Time      `gorm:"column:created_at"`
	UpdatedAt         time.Time      `gorm:"column:updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"column:deleted_at;index"`

	Unit       *Unit       `gorm:"foreignKey:UnitID"`
	Department *Department `gorm:"foreignKey:DepartmentID"`
	Doctor     *Doctor     `gorm:"foreignKey:EmployeeID"`
}

// TableName memetakan ke tabel employees.
func (Employee) TableName() string { return "employees" }

// Doctor memetakan tabel doctors (profil dokter, 1:1 dengan employee).
type Doctor struct {
	ID                 int64          `gorm:"primaryKey"`
	EmployeeID         int64          `gorm:"column:employee_id"`
	BPJSDoctorCode     *string        `gorm:"column:bpjs_doctor_code"`
	IsDPJP             bool           `gorm:"column:is_dpjp"`
	IsConsultant       bool           `gorm:"column:is_consultant"`
	IsSurgeon          bool           `gorm:"column:is_surgeon"`
	IsAnesthesiologist bool           `gorm:"column:is_anesthesiologist"`
	IsRadiologist      bool           `gorm:"column:is_radiologist"`
	IsPathologist      bool           `gorm:"column:is_pathologist"`
	MainPolyclinicID   *int64         `gorm:"column:main_polyclinic_id"`
	CreatedAt          time.Time      `gorm:"column:created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index"`

	MainPolyclinic *Polyclinic `gorm:"foreignKey:MainPolyclinicID"`
}

// TableName memetakan ke tabel doctors.
func (Doctor) TableName() string { return "doctors" }

// Credential memetakan tabel employee_credentials (STR/SIP/SIK/SIPA/sertifikat).
type Credential struct {
	ID             int64          `gorm:"primaryKey"`
	EmployeeID     int64          `gorm:"column:employee_id"`
	CredentialType string         `gorm:"column:credential_type"`
	CredentialNo   string         `gorm:"column:credential_no"`
	Issuer         *string        `gorm:"column:issuer"`
	IssuedDate     *time.Time     `gorm:"column:issued_date;type:date"`
	ExpiryDate     *time.Time     `gorm:"column:expiry_date;type:date"`
	FilePath       *string        `gorm:"column:file_path"`
	ReminderDays   int            `gorm:"column:reminder_days"`
	Status         string         `gorm:"column:status"`
	Notes          *string        `gorm:"column:notes"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at;index"`

	Employee *Employee `gorm:"foreignKey:EmployeeID"`
}

// TableName memetakan ke tabel employee_credentials.
func (Credential) TableName() string { return "employee_credentials" }

// Unit memetakan tabel units (lookup).
type Unit struct {
	ID       int64  `gorm:"primaryKey"`
	Code     string `gorm:"column:code"`
	Name     string `gorm:"column:name"`
	UnitType string `gorm:"column:unit_type"`
	IsActive bool   `gorm:"column:is_active"`
}

// TableName memetakan ke tabel units.
func (Unit) TableName() string { return "units" }

// Department memetakan tabel departments (KSM/SMF dan departemen non-medis).
type Department struct {
	ID       int64  `gorm:"primaryKey"`
	Code     string `gorm:"column:code"`
	Name     string `gorm:"column:name"`
	DeptType string `gorm:"column:dept_type"`
	IsActive bool   `gorm:"column:is_active"`
}

// TableName memetakan ke tabel departments.
func (Department) TableName() string { return "departments" }

// Polyclinic memetakan tabel polyclinics (lookup).
type Polyclinic struct {
	ID   int64  `gorm:"primaryKey"`
	Code string `gorm:"column:code"`
	Name string `gorm:"column:name"`
}

// TableName memetakan ke tabel polyclinics.
func (Polyclinic) TableName() string { return "polyclinics" }

// Profesi yang wajib memiliki STR + SIP/SIK/SIPA aktif untuk praktik.
var licensedProfessions = map[string]bool{
	"DOKTER_UMUM": true, "DOKTER_SPESIALIS": true, "DOKTER_SUBSPESIALIS": true, "DOKTER_GIGI": true, "DOKTER_GIGI_SPESIALIS": true,
	"PERAWAT": true, "BIDAN": true, "APOTEKER": true, "TTK": true, "AHLI_GIZI": true, "ANALIS_LAB": true,
	"RADIOGRAFER": true, "FISIOTERAPIS": true, "PSIKOLOG": true,
}

// Profesi dokter (memiliki profil di tabel doctors).
var doctorProfessions = map[string]bool{
	"DOKTER_UMUM": true, "DOKTER_SPESIALIS": true, "DOKTER_SUBSPESIALIS": true, "DOKTER_GIGI": true, "DOKTER_GIGI_SPESIALIS": true,
}

// IsLicensedProfession memberi tahu apakah profesi wajib STR/SIP.
func IsLicensedProfession(p string) bool { return licensedProfessions[p] }

// IsDoctorProfession memberi tahu apakah profesi termasuk dokter/dokter gigi.
func IsDoctorProfession(p string) bool { return doctorProfessions[p] }

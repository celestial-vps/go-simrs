package hris_employee

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis pegawai & kredensial.
type Service interface {
	ListEmployees(ctx context.Context, q ListEmployeesQuery) ([]EmployeeResponse, int64, error)
	GetEmployee(ctx context.Context, id int64) (*EmployeeResponse, error)
	CreateEmployee(ctx context.Context, req EmployeeRequest) (*EmployeeResponse, error)
	UpdateEmployee(ctx context.Context, id int64, req EmployeeRequest) (*EmployeeResponse, error)
	DeleteEmployee(ctx context.Context, id int64) error
	PracticeStatus(ctx context.Context, employeeID int64) (*PracticeStatus, error)
	EnsureCanPractice(ctx context.Context, employeeID int64, on time.Time) error

	ListCredentials(ctx context.Context, employeeID int64) ([]CredentialResponse, error)
	CreateCredential(ctx context.Context, employeeID int64, req CredentialRequest) (*CredentialResponse, error)
	UpdateCredential(ctx context.Context, id int64, req CredentialRequest) (*CredentialResponse, error)
	DeleteCredential(ctx context.Context, id int64) error
	ListExpiring(ctx context.Context, q ExpiryQuery) ([]CredentialResponse, int64, error)
	ExpirySummary(ctx context.Context) (*ExpirySummary, error)
	RunExpiryCheck(ctx context.Context) (*ExpiryCheckResult, error)

	Lookups(ctx context.Context) (map[string][]RefItem, error)
	Polyclinics(ctx context.Context, search string) ([]RefItem, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

var validProfessions = map[string]bool{
	"DOKTER_UMUM": true, "DOKTER_SPESIALIS": true, "DOKTER_SUBSPESIALIS": true, "DOKTER_GIGI": true, "DOKTER_GIGI_SPESIALIS": true,
	"PERAWAT": true, "BIDAN": true, "APOTEKER": true, "TTK": true, "AHLI_GIZI": true, "ANALIS_LAB": true, "RADIOGRAFER": true,
	"FISIOTERAPIS": true, "PSIKOLOG": true, "SANITARIAN": true, "REKAM_MEDIS": true, "TEKNISI": true, "ADMINISTRASI": true,
	"KEUANGAN": true, "LOGISTIK": true, "SECURITY": true, "DRIVER": true, "MANAJEMEN": true, "LAINNYA": true,
}

// ================================================================ Pegawai

func (s *service) ListEmployees(ctx context.Context, q ListEmployeesQuery) ([]EmployeeResponse, int64, error) {
	rows, total, err := s.repo.ListEmployees(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]EmployeeResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toEmployeeResponse(&rows[i]))
	}
	return out, total, nil
}

func (s *service) GetEmployee(ctx context.Context, id int64) (*EmployeeResponse, error) {
	e, err := s.repo.GetEmployee(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	r := toEmployeeResponse(e)
	ps, err := s.PracticeStatus(ctx, id)
	if err != nil {
		return nil, err
	}
	r.Practice = ps
	return &r, nil
}

func (s *service) CreateEmployee(ctx context.Context, req EmployeeRequest) (*EmployeeResponse, error) {
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		e := &Employee{}
		if err := s.applyEmployee(ctx, repo, e, req, 0); err != nil {
			return err
		}
		if e.Status == "" {
			e.Status = "AKTIF"
		}
		if err := repo.CreateEmployee(ctx, e); err != nil {
			return err
		}
		if err := s.syncDoctor(ctx, repo, e, req.Doctor); err != nil {
			return err
		}
		id = e.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetEmployee(ctx, id)
}

func (s *service) UpdateEmployee(ctx context.Context, id int64, req EmployeeRequest) (*EmployeeResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		e, err := repo.GetEmployee(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		prevStatus := e.Status
		if err := s.applyEmployee(ctx, repo, e, req, id); err != nil {
			return err
		}
		if err := repo.SaveEmployee(ctx, e); err != nil {
			return err
		}
		if err := s.syncDoctor(ctx, repo, e, req.Doctor); err != nil {
			return err
		}
		// Pegawai yang berhenti/nonaktif tidak boleh memiliki jadwal praktik aktif.
		if prevStatus != e.Status && (e.Status == "NONAKTIF" || e.Status == "RESIGN" || e.Status == "PENSIUN") {
			if _, err := repo.DeactivateDoctorSchedules(ctx, id, "Pegawai berstatus "+e.Status); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetEmployee(ctx, id)
}

func (s *service) DeleteEmployee(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if _, err := repo.GetEmployee(ctx, id, true); err != nil {
			return notFoundOr(err)
		}
		if _, err := repo.DeactivateDoctorSchedules(ctx, id, "Data pegawai dihapus"); err != nil {
			return err
		}
		if err := repo.SoftDeleteDoctorByEmployee(ctx, id); err != nil {
			return err
		}
		return repo.SoftDeleteEmployee(ctx, id)
	})
}

// applyEmployee memvalidasi request dan menyalin nilainya ke entity.
func (s *service) applyEmployee(ctx context.Context, repo Repository, e *Employee, req EmployeeRequest, exceptID int64) error {
	fields := map[string]string{}
	req.EmployeeNo = strings.TrimSpace(req.EmployeeNo)
	req.Profession = strings.ToUpper(strings.TrimSpace(req.Profession))

	if !validProfessions[req.Profession] {
		fields["profession"] = "Profesi tidak dikenal"
	}
	if dup, err := repo.EmployeeNoExists(ctx, req.EmployeeNo, exceptID); err != nil {
		return err
	} else if dup {
		fields["employee_no"] = "NIP/No. pegawai sudah dipakai"
	}
	if nik := trimPtr(req.NIK); nik != nil {
		if dup, err := repo.NIKExists(ctx, *nik, exceptID); err != nil {
			return err
		} else if dup {
			fields["nik"] = "NIK sudah terdaftar pada pegawai lain"
		}
	}
	birth, err := response.ParseOptionalDate("birth_date", req.BirthDate)
	if err != nil {
		return err
	}
	join, err := response.ParseOptionalDate("join_date", req.JoinDate)
	if err != nil {
		return err
	}
	end, err := response.ParseOptionalDate("end_date", req.EndDate)
	if err != nil {
		return err
	}
	if birth != nil && birth.After(response.Today()) {
		fields["birth_date"] = "Tanggal lahir tidak boleh di masa depan"
	}
	if join != nil && end != nil && end.Before(*join) {
		fields["end_date"] = "Tanggal berakhir harus setelah tanggal bergabung"
	}
	if (req.EmployeeType == "KONTRAK" || req.EmployeeType == "MITRA" || req.EmployeeType == "PPDS" || req.EmployeeType == "KOAS" || req.EmployeeType == "MAGANG") && end == nil {
		fields["end_date"] = "Wajib diisi untuk pegawai kontrak, dokter mitra, PPDS/Koas, dan magang"
	}
	if req.EmployeeType == "MITRA" && !IsDoctorProfession(req.Profession) {
		fields["employee_type"] = "Status MITRA hanya untuk dokter/dokter gigi"
	}
	if (req.EmployeeType == "PPDS" || req.EmployeeType == "KOAS") && !IsDoctorProfession(req.Profession) {
		fields["profession"] = "PPDS/Koas harus berprofesi dokter"
	}
	if req.UnitID != nil {
		if ok, err := repo.UnitExists(ctx, *req.UnitID); err != nil {
			return err
		} else if !ok {
			fields["unit_id"] = "Unit tidak ditemukan"
		}
	}
	if req.DepartmentID != nil {
		if ok, err := repo.DepartmentExists(ctx, *req.DepartmentID); err != nil {
			return err
		} else if !ok {
			fields["department_id"] = "Departemen/KSM tidak ditemukan"
		}
	}
	if req.Doctor != nil && req.Doctor.MainPolyclinicID != nil {
		if ok, err := repo.PolyclinicExists(ctx, *req.Doctor.MainPolyclinicID); err != nil {
			return err
		} else if !ok {
			fields["doctor.main_polyclinic_id"] = "Poliklinik tidak ditemukan"
		}
	}
	if len(fields) > 0 {
		return response.Unprocessable("Data pegawai tidak valid", fields)
	}

	e.EmployeeNo = req.EmployeeNo
	e.FullName = strings.TrimSpace(req.FullName)
	e.FrontTitle = trimPtr(req.FrontTitle)
	e.BackTitle = trimPtr(req.BackTitle)
	e.NIK = trimPtr(req.NIK)
	e.Gender = req.Gender
	e.BirthPlace = trimPtr(req.BirthPlace)
	e.BirthDate = birth
	e.EmployeeType = req.EmployeeType
	e.Profession = req.Profession
	e.Specialization = trimPtr(req.Specialization)
	e.PositionTitle = trimPtr(req.PositionTitle)
	e.UnitID = req.UnitID
	e.DepartmentID = req.DepartmentID
	e.JoinDate = join
	e.EndDate = end
	e.MaritalStatus = trimPtr(req.MaritalStatus)
	e.PTKPStatus = req.PTKPStatus
	e.NPWP = trimPtr(req.NPWP)
	e.BPJSKesNo = trimPtr(req.BPJSKesNo)
	e.BPJSTKNo = trimPtr(req.BPJSTKNo)
	e.BankName = trimPtr(req.BankName)
	e.BankAccountNo = trimPtr(req.BankAccountNo)
	e.BankAccountName = trimPtr(req.BankAccountName)
	e.Address = trimPtr(req.Address)
	e.Phone = trimPtr(req.Phone)
	e.Email = trimPtr(req.Email)
	e.IHSPractitionerID = trimPtr(req.IHSPractitioner)
	e.RFIDTag = trimPtr(req.RFIDTag)
	if req.Status != "" {
		e.Status = req.Status
	}
	return nil
}

// syncDoctor membuat/memperbarui/menghapus profil dokter sesuai profesi.
func (s *service) syncDoctor(ctx context.Context, repo Repository, e *Employee, in *DoctorProfileInput) error {
	existing, err := repo.GetDoctorByEmployee(ctx, e.ID, true)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if !IsDoctorProfession(e.Profession) {
		if existing != nil && !existing.DeletedAt.Valid {
			if _, err := repo.DeactivateDoctorSchedules(ctx, e.ID, "Profesi bukan dokter"); err != nil {
				return err
			}
			return repo.SoftDeleteDoctorByEmployee(ctx, e.ID)
		}
		return nil
	}
	if in == nil {
		in = &DoctorProfileInput{IsDPJP: e.EmployeeType != "PPDS" && e.EmployeeType != "KOAS"}
	}
	if (e.EmployeeType == "PPDS" || e.EmployeeType == "KOAS") && in.IsDPJP {
		return response.Unprocessable("PPDS/Koas tidak dapat menjadi DPJP", map[string]string{"doctor.is_dpjp": "PPDS/Koas wajib di bawah supervisi DPJP"})
	}
	d := existing
	if d == nil {
		d = &Doctor{EmployeeID: e.ID}
	}
	d.BPJSDoctorCode = trimPtr(in.BPJSDoctorCode)
	d.IsDPJP = in.IsDPJP
	d.IsConsultant = in.IsConsultant
	d.IsSurgeon = in.IsSurgeon
	d.IsAnesthesiologist = in.IsAnesthesiologist
	d.IsRadiologist = in.IsRadiologist
	d.IsPathologist = in.IsPathologist
	d.MainPolyclinicID = in.MainPolyclinicID
	d.DeletedAt = gorm.DeletedAt{}
	if d.ID == 0 {
		return repo.CreateDoctor(ctx, d)
	}
	return repo.SaveDoctor(ctx, d)
}

// ================================================================ Status praktik

func (s *service) PracticeStatus(ctx context.Context, employeeID int64) (*PracticeStatus, error) {
	e, err := s.repo.GetEmployee(ctx, employeeID, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	creds, err := s.repo.ListCredentials(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	ps := &PracticeStatus{RequiresLicense: IsLicensedProfession(e.Profession), CanPractice: true, Reasons: []string{}}
	today := response.Today()

	var nearest *time.Time
	hasSTR, hasSIP := false, false
	for i := range creds {
		c := creds[i]
		st := computeStatus(&c, today)
		valid := st == CredStatusActive || st == CredStatusExpiring || st == CredStatusRenewal
		switch c.CredentialType {
		case "STR":
			hasSTR = hasSTR || valid
		case "SIP", "SIK", "SIPA", "SIPP", "SIKTTK":
			hasSIP = hasSIP || valid
		}
		if valid && c.ExpiryDate != nil && (nearest == nil || c.ExpiryDate.Before(*nearest)) {
			nearest = c.ExpiryDate
		}
	}
	if nearest != nil {
		ps.NearestExpiry = response.DatePtr(nearest)
		d := response.DaysBetween(today, *nearest)
		ps.DaysRemaining = &d
	}

	if e.Status != "AKTIF" {
		ps.CanPractice = false
		ps.Reasons = append(ps.Reasons, "Status pegawai "+e.Status)
	}
	if ps.RequiresLicense {
		ok, err := s.repo.CanPractice(ctx, employeeID, today)
		if err != nil {
			return nil, err
		}
		if !hasSTR {
			ps.Reasons = append(ps.Reasons, "STR tidak ada atau sudah tidak berlaku")
		}
		if !hasSIP {
			ps.Reasons = append(ps.Reasons, "Izin praktik/kerja (SIP/SIK/SIPA/SIPP/SIKTTK) tidak ada atau sudah tidak berlaku")
		}
		if !ok {
			ps.CanPractice = false
		}
	}
	return ps, nil
}

// EnsureCanPractice dipakai modul lain (jadwal shift/praktik) untuk memblokir pegawai dengan izin mati.
func (s *service) EnsureCanPractice(ctx context.Context, employeeID int64, on time.Time) error {
	e, err := s.repo.GetEmployee(ctx, employeeID, false)
	if err != nil {
		return notFoundOr(err)
	}
	if e.Status != "AKTIF" {
		return response.Unprocessable("Pegawai tidak aktif", map[string]string{"employee_id": "Status pegawai " + e.Status})
	}
	if !IsLicensedProfession(e.Profession) {
		return nil
	}
	ok, err := s.repo.CanPractice(ctx, employeeID, on)
	if err != nil {
		return err
	}
	if !ok {
		return response.Unprocessable(
			fmt.Sprintf("%s tidak memiliki STR dan SIP/SIK yang berlaku pada %s", e.FullName, on.Format("02-01-2006")),
			map[string]string{"employee_id": "Izin praktik (STR/SIP) kedaluwarsa atau belum diinput"})
	}
	return nil
}

// ================================================================ Kredensial

func (s *service) ListCredentials(ctx context.Context, employeeID int64) ([]CredentialResponse, error) {
	if _, err := s.repo.GetEmployee(ctx, employeeID, false); err != nil {
		return nil, notFoundOr(err)
	}
	rows, err := s.repo.ListCredentials(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	today := response.Today()
	out := make([]CredentialResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toCredentialResponse(&rows[i], today))
	}
	return out, nil
}

func (s *service) CreateCredential(ctx context.Context, employeeID int64, req CredentialRequest) (*CredentialResponse, error) {
	if _, err := s.repo.GetEmployee(ctx, employeeID, false); err != nil {
		return nil, notFoundOr(err)
	}
	c := &Credential{EmployeeID: employeeID, ReminderDays: DefaultExpiryWindowDays, Status: CredStatusActive}
	if err := applyCredential(c, req); err != nil {
		return nil, err
	}
	if err := s.repo.CreateCredential(ctx, c); err != nil {
		return nil, err
	}
	if err := s.afterCredentialChange(ctx); err != nil {
		return nil, err
	}
	saved, err := s.repo.GetCredential(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	r := toCredentialResponse(saved, response.Today())
	return &r, nil
}

func (s *service) UpdateCredential(ctx context.Context, id int64, req CredentialRequest) (*CredentialResponse, error) {
	c, err := s.repo.GetCredential(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if err := applyCredential(c, req); err != nil {
		return nil, err
	}
	if err := s.repo.SaveCredential(ctx, c); err != nil {
		return nil, err
	}
	if err := s.afterCredentialChange(ctx); err != nil {
		return nil, err
	}
	saved, err := s.repo.GetCredential(ctx, id)
	if err != nil {
		return nil, err
	}
	r := toCredentialResponse(saved, response.Today())
	return &r, nil
}

func (s *service) DeleteCredential(ctx context.Context, id int64) error {
	if _, err := s.repo.GetCredential(ctx, id); err != nil {
		return notFoundOr(err)
	}
	if err := s.repo.SoftDeleteCredential(ctx, id); err != nil {
		return err
	}
	return s.afterCredentialChange(ctx)
}

// afterCredentialChange menjalankan blokir otomatis supaya jadwal dokter yang izinnya tidak lagi valid langsung nonaktif.
func (s *service) afterCredentialChange(ctx context.Context) error {
	_, err := s.repo.RunExpiryBlock(ctx)
	return err
}

func (s *service) ListExpiring(ctx context.Context, q ExpiryQuery) ([]CredentialResponse, int64, error) {
	if q.WithinDays <= 0 {
		q.WithinDays = DefaultExpiryWindowDays
	}
	if q.WithinDays > 730 {
		q.WithinDays = 730
	}
	rows, total, err := s.repo.ListExpiring(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	today := response.Today()
	out := make([]CredentialResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toCredentialResponse(&rows[i], today))
	}
	return out, total, nil
}

func (s *service) ExpirySummary(ctx context.Context) (*ExpirySummary, error) {
	return s.repo.ExpirySummary(ctx)
}

func (s *service) RunExpiryCheck(ctx context.Context) (*ExpiryCheckResult, error) {
	n, err := s.repo.RunExpiryBlock(ctx)
	if err != nil {
		return nil, err
	}
	marked, err := s.repo.CountExpiredMarked(ctx)
	if err != nil {
		return nil, err
	}
	return &ExpiryCheckResult{BlockedSchedules: n, ExpiredMarked: marked}, nil
}

// ================================================================ Lookup

func (s *service) Lookups(ctx context.Context) (map[string][]RefItem, error) {
	units, err := s.repo.ListUnits(ctx)
	if err != nil {
		return nil, err
	}
	depts, err := s.repo.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]RefItem{"units": {}, "departments": {}}
	for _, u := range units {
		out["units"] = append(out["units"], RefItem{ID: u.ID, Code: u.Code, Name: u.Name})
	}
	for _, d := range depts {
		out["departments"] = append(out["departments"], RefItem{ID: d.ID, Code: d.Code, Name: d.Name})
	}
	return out, nil
}

func (s *service) Polyclinics(ctx context.Context, search string) ([]RefItem, error) {
	rows, err := s.repo.ListPolyclinics(ctx, search)
	if err != nil {
		return nil, err
	}
	out := make([]RefItem, 0, len(rows))
	for _, p := range rows {
		out = append(out, RefItem{ID: p.ID, Code: p.Code, Name: p.Name})
	}
	return out, nil
}

// ================================================================ helper

func applyCredential(c *Credential, req CredentialRequest) error {
	issued, err := response.ParseOptionalDate("issued_date", req.IssuedDate)
	if err != nil {
		return err
	}
	expiry, err := response.ParseOptionalDate("expiry_date", req.ExpiryDate)
	if err != nil {
		return err
	}
	fields := map[string]string{}
	if issued != nil && issued.After(response.Today()) {
		fields["issued_date"] = "Tanggal terbit tidak boleh di masa depan"
	}
	if issued != nil && expiry != nil && !expiry.After(*issued) {
		fields["expiry_date"] = "Tanggal berakhir harus setelah tanggal terbit"
	}
	// SIP/SIK/SIPA selalu punya masa berlaku; STR dapat berlaku seumur hidup.
	if expiry == nil && (req.CredentialType == "SIP" || req.CredentialType == "SIK" || req.CredentialType == "SIPA" || req.CredentialType == "SIPP" || req.CredentialType == "SIKTTK") {
		fields["expiry_date"] = "Wajib diisi untuk " + req.CredentialType
	}
	if len(fields) > 0 {
		return response.Unprocessable("Data kredensial tidak valid", fields)
	}
	c.CredentialType = req.CredentialType
	c.CredentialNo = strings.TrimSpace(req.CredentialNo)
	c.Issuer = trimPtr(req.Issuer)
	c.IssuedDate = issued
	c.ExpiryDate = expiry
	c.FilePath = trimPtr(req.FilePath)
	c.Notes = trimPtr(req.Notes)
	if req.ReminderDays != nil {
		c.ReminderDays = *req.ReminderDays
	}
	switch {
	case req.Status == CredStatusRevoked || req.Status == CredStatusRenewal:
		c.Status = req.Status
	case expiry != nil && expiry.Before(response.Today()):
		c.Status = CredStatusExpired
	default:
		c.Status = CredStatusActive
	}
	return nil
}

// computeStatus menghitung status efektif: KEDALUWARSA / HAMPIR_HABIS (< 6 bulan) / AKTIF / DICABUT.
func computeStatus(c *Credential, today time.Time) string {
	if c.Status == CredStatusRevoked {
		return CredStatusRevoked
	}
	if c.ExpiryDate != nil {
		days := response.DaysBetween(today, *c.ExpiryDate)
		if days < 0 {
			return CredStatusExpired
		}
		if days <= DefaultExpiryWindowDays {
			return CredStatusExpiring
		}
	}
	if c.Status == CredStatusRenewal {
		return CredStatusRenewal
	}
	return CredStatusActive
}

func toCredentialResponse(c *Credential, today time.Time) CredentialResponse {
	st := computeStatus(c, today)
	r := CredentialResponse{
		ID: c.ID, EmployeeID: c.EmployeeID, CredentialType: c.CredentialType, CredentialNo: c.CredentialNo,
		Issuer: c.Issuer, IssuedDate: response.DatePtr(c.IssuedDate), ExpiryDate: response.DatePtr(c.ExpiryDate),
		FilePath: c.FilePath, ReminderDays: c.ReminderDays, StoredStatus: c.Status, ComputedStatus: st, Notes: c.Notes,
	}
	if c.ExpiryDate != nil {
		d := response.DaysBetween(today, *c.ExpiryDate)
		r.DaysRemaining = &d
	}
	isLicense := c.CredentialType == "STR" || c.CredentialType == "SIP" || c.CredentialType == "SIK" ||
		c.CredentialType == "SIPA" || c.CredentialType == "SIPP" || c.CredentialType == "SIKTTK"
	r.BlocksPractice = isLicense && (st == CredStatusExpired || st == CredStatusRevoked)
	if c.Employee != nil {
		r.EmployeeName = c.Employee.FullName
		r.EmployeeNo = c.Employee.EmployeeNo
		r.Profession = c.Employee.Profession
	}
	return r
}

func toEmployeeResponse(e *Employee) EmployeeResponse {
	r := EmployeeResponse{
		ID: e.ID, EmployeeNo: e.EmployeeNo, FullName: e.FullName, DisplayName: displayName(e),
		FrontTitle: e.FrontTitle, BackTitle: e.BackTitle, NIK: e.NIK, Gender: e.Gender, BirthPlace: e.BirthPlace,
		BirthDate: response.DatePtr(e.BirthDate), EmployeeType: e.EmployeeType, Profession: e.Profession,
		Specialization: e.Specialization, PositionTitle: e.PositionTitle, JoinDate: response.DatePtr(e.JoinDate),
		EndDate: response.DatePtr(e.EndDate), MaritalStatus: e.MaritalStatus, PTKPStatus: e.PTKPStatus, NPWP: e.NPWP,
		BPJSKesNo: e.BPJSKesNo, BPJSTKNo: e.BPJSTKNo, BankName: e.BankName, BankAccountNo: e.BankAccountNo,
		BankAccountName: e.BankAccountName, Address: e.Address, Phone: e.Phone, Email: e.Email,
		IHSPractitionerID: e.IHSPractitionerID, RFIDTag: e.RFIDTag, Status: e.Status, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
	if e.Unit != nil {
		r.Unit = &RefItem{ID: e.Unit.ID, Code: e.Unit.Code, Name: e.Unit.Name}
	}
	if e.Department != nil {
		r.Department = &RefItem{ID: e.Department.ID, Code: e.Department.Code, Name: e.Department.Name}
	}
	if e.Doctor != nil && !e.Doctor.DeletedAt.Valid {
		d := e.Doctor
		r.Doctor = &DoctorProfileResponse{
			ID: d.ID, BPJSDoctorCode: d.BPJSDoctorCode, IsDPJP: d.IsDPJP, IsConsultant: d.IsConsultant, IsSurgeon: d.IsSurgeon,
			IsAnesthesiologist: d.IsAnesthesiologist, IsRadiologist: d.IsRadiologist, IsPathologist: d.IsPathologist,
		}
		if d.MainPolyclinic != nil {
			r.Doctor.MainPolyclinic = &RefItem{ID: d.MainPolyclinic.ID, Code: d.MainPolyclinic.Code, Name: d.MainPolyclinic.Name}
		}
	}
	return r
}

func displayName(e *Employee) string {
	name := e.FullName
	if e.FrontTitle != nil && *e.FrontTitle != "" {
		name = *e.FrontTitle + " " + name
	}
	if e.BackTitle != nil && *e.BackTitle != "" {
		name = name + ", " + *e.BackTitle
	}
	return name
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

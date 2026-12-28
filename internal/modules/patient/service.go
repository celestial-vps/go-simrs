package patient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/dberr"
	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// DuplicateError dikembalikan saat penyimpanan pasien baru ditahan karena ada kandidat duplikat.
type DuplicateError struct{ Result *DuplicateCheckResponse }

func (e *DuplicateError) Error() string {
	return "Ditemukan pasien yang mirip. Periksa daftar kandidat atau simpan dengan ignore_duplicates=true"
}

// Service adalah logika bisnis EMPI.
type Service interface {
	List(ctx context.Context, q ListQuery) ([]PatientResponse, int64, error)
	Get(ctx context.Context, id int64) (*PatientResponse, error)
	Create(ctx context.Context, req PatientRequest) (*PatientResponse, error)
	Update(ctx context.Context, id int64, req PatientRequest) (*PatientResponse, error)
	SetStatus(ctx context.Context, id int64, status string) (*PatientResponse, error)
	MarkDeceased(ctx context.Context, id int64, req DeceasedRequest) (*PatientResponse, error)
	Delete(ctx context.Context, id int64) error

	CheckDuplicates(ctx context.Context, req DuplicateCheckRequest) (*DuplicateCheckResponse, error)
	ScanDuplicates(ctx context.Context) (*ScanResult, error)
	ListCandidates(ctx context.Context, status string, patientID int64, page, perPage int) ([]CandidateResponse, int64, error)
	UpdateCandidateStatus(ctx context.Context, id int64, status string, userID int64) (*CandidateResponse, error)

	Merge(ctx context.Context, req MergeRequest, userID int64) (*MergeLogResponse, error)
	Unmerge(ctx context.Context, logID int64) (*MergeLogResponse, error)
	ListMergeLogs(ctx context.Context, patientID int64, page, perPage int) ([]MergeLogResponse, int64, error)

	ListInsurances(ctx context.Context, patientID int64) ([]InsuranceResponse, error)
	CreateInsurance(ctx context.Context, patientID int64, req InsuranceRequest) (*InsuranceResponse, error)
	UpdateInsurance(ctx context.Context, patientID, id int64, req InsuranceRequest) (*InsuranceResponse, error)
	DeleteInsurance(ctx context.Context, patientID, id int64) error
	ListPayers(ctx context.Context, payerType string) ([]PayerBrief, error)

	ParseOCR(req OCRParseRequest) OCRParseResponse
	SaveOCR(ctx context.Context, patientID int64, req OCRSaveRequest, userID int64) (*OCRDocumentResponse, error)
	ListOCR(ctx context.Context, patientID int64) ([]OCRDocumentResponse, error)

	PrintWristband(ctx context.Context, patientID int64, req WristbandRequest, userID int64) (*WristbandResponse, error)
	Visits(ctx context.Context, patientID int64, page, perPage int) ([]VisitSummary, int64, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

// ================================================================ helper

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

func trimPtr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

// clean mengubah string kosong menjadi nil.
func clean(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

func upperClean(s *string) *string {
	v := clean(s)
	if v == nil {
		return nil
	}
	u := strings.ToUpper(*v)
	return &u
}

var nonDigit = regexp.MustCompile(`\D`)

func digitsOnly(s string) string { return nonDigit.ReplaceAllString(s, "") }

// ageOf menghitung umur (tahun, bulan, hari) pada tanggal at.
func ageOf(birth, at time.Time) (int, int, int) {
	y, m, d := at.Year()-birth.Year(), int(at.Month())-int(birth.Month()), at.Day()-birth.Day()
	if d < 0 {
		m--
		d += time.Date(at.Year(), at.Month(), 0, 0, 0, 0, 0, time.Local).Day()
	}
	if m < 0 {
		y--
		m += 12
	}
	return y, m, d
}

func ageString(birth time.Time) (string, int) {
	y, m, d := ageOf(birth, response.Today())
	if y < 0 {
		return "-", 0
	}
	if y == 0 && m == 0 {
		return fmt.Sprintf("%d hr", d), 0
	}
	if y == 0 {
		return fmt.Sprintf("%d bl %d hr", m, d), 0
	}
	return fmt.Sprintf("%d th %d bl", y, m), y
}

func toResponse(p *Patient) PatientResponse {
	age, years := ageString(p.BirthDate)
	return PatientResponse{
		ID: p.ID, MedicalRecordNo: p.MedicalRecordNo, NIK: p.NIK, BPJSCardNo: p.BPJSCardNo, IHSPatientID: p.IHSPatientID,
		FullName: p.FullName, Gender: p.Gender, BirthPlace: p.BirthPlace, BirthDate: response.DateString(p.BirthDate),
		Age: age, AgeYears: years, BloodType: p.BloodType, Rhesus: p.Rhesus, Religion: p.Religion,
		MaritalStatus: p.MaritalStatus, Education: p.Education, Occupation: p.Occupation, Nationality: p.Nationality,
		MotherName: p.MotherName, Address: p.Address, RT: p.RT, RW: p.RW, VillageName: p.VillageName,
		DistrictName: p.DistrictName, CityName: p.CityName, ProvinceName: p.ProvinceName, PostalCode: p.PostalCode,
		Phone: p.Phone, WhatsappNo: p.WhatsappNo, Email: p.Email, GuardianName: p.GuardianName,
		GuardianRelation: p.GuardianRelation, GuardianPhone: p.GuardianPhone, AllergySummary: p.AllergySummary,
		BarcodeValue: p.BarcodeValue, RFIDTag: p.RFIDTag, IsVIP: p.IsVIP, IsDeceased: p.IsDeceased,
		DeceasedAt: p.DeceasedAt, Status: p.Status, MergedIntoID: p.MergedIntoID, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func parseBirthDate(raw string) (time.Time, error) {
	d, err := response.ParseDate("birth_date", raw)
	if err != nil {
		return d, err
	}
	if d.After(response.Today()) {
		return d, response.Unprocessable("Tanggal lahir tidak valid", map[string]string{"birth_date": "Tidak boleh di masa depan"})
	}
	if d.Before(response.Today().AddDate(-150, 0, 0)) {
		return d, response.Unprocessable("Tanggal lahir tidak valid", map[string]string{"birth_date": "Lebih dari 150 tahun"})
	}
	return d, nil
}

// nikWarnings memeriksa konsistensi NIK dengan tanggal lahir & jenis kelamin (digit 7-12 = DDMMYY, perempuan DD+40).
func nikWarnings(nik string, birth time.Time, gender string) []string {
	var w []string
	if len(nik) != 16 || digitsOnly(nik) != nik {
		return w
	}
	var dd, mm, yy int
	if _, err := fmt.Sscanf(nik[6:12], "%2d%2d%2d", &dd, &mm, &yy); err != nil {
		return append(w, "Digit 7-12 NIK tidak dapat dibaca sebagai tanggal lahir")
	}
	female := dd > 40
	if female {
		dd -= 40
	}
	if gender == "P" && !female {
		w = append(w, "NIK menunjukkan jenis kelamin laki-laki (tanggal pada NIK tidak ditambah 40)")
	}
	if gender == "L" && female {
		w = append(w, "NIK menunjukkan jenis kelamin perempuan (tanggal pada NIK ditambah 40)")
	}
	if !birth.IsZero() && (dd != birth.Day() || mm != int(birth.Month()) || yy != birth.Year()%100) {
		w = append(w, fmt.Sprintf("Tanggal lahir pada NIK (%02d-%02d-%02d) berbeda dengan tanggal lahir yang diisi", dd, mm, yy))
	}
	if nik[:6] == "000000" {
		w = append(w, "Kode wilayah NIK tidak valid")
	}
	return w
}

// applyRequest menyalin isi request ke model.
func applyRequest(p *Patient, req PatientRequest, birth time.Time) {
	p.NIK = clean(req.NIK)
	p.BPJSCardNo = clean(req.BPJSCardNo)
	p.IHSPatientID = clean(req.IHSPatientID)
	p.FullName = strings.ToUpper(strings.Join(strings.Fields(req.FullName), " "))
	p.Gender = req.Gender
	p.BirthPlace = upperClean(req.BirthPlace)
	p.BirthDate = birth
	p.BloodType = clean(req.BloodType)
	p.Rhesus = clean(req.Rhesus)
	p.Religion = upperClean(req.Religion)
	p.MaritalStatus = upperClean(req.MaritalStatus)
	p.Education = upperClean(req.Education)
	p.Occupation = upperClean(req.Occupation)
	p.Nationality = "WNI"
	if n := upperClean(req.Nationality); n != nil {
		p.Nationality = *n
	}
	p.MotherName = upperClean(req.MotherName)
	p.Address = clean(req.Address)
	p.RT = clean(req.RT)
	p.RW = clean(req.RW)
	p.VillageName = upperClean(req.VillageName)
	p.DistrictName = upperClean(req.DistrictName)
	p.CityName = upperClean(req.CityName)
	p.ProvinceName = upperClean(req.ProvinceName)
	p.PostalCode = clean(req.PostalCode)
	p.Phone = clean(req.Phone)
	p.WhatsappNo = clean(req.WhatsappNo)
	p.Email = clean(req.Email)
	p.GuardianName = upperClean(req.GuardianName)
	p.GuardianRelation = upperClean(req.GuardianRelation)
	p.GuardianPhone = clean(req.GuardianPhone)
	p.AllergySummary = clean(req.AllergySummary)
	p.RFIDTag = clean(req.RFIDTag)
	p.IsVIP = req.IsVIP
}

func (s *service) ensureNIKFree(ctx context.Context, repo Repository, nik *string, exceptID int64) error {
	if nik == nil {
		return nil
	}
	other, err := repo.FindActiveByNIK(ctx, *nik, exceptID)
	if err == nil && other != nil {
		return response.Conflict(fmt.Sprintf("NIK sudah terdaftar atas nama %s (No. RM %s)", other.FullName, other.MedicalRecordNo))
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

func uniqueToConflict(err error) error {
	if name, ok := dberr.UniqueViolation(err); ok {
		switch name {
		case "uq_patients_mr":
			return response.Conflict("No. RM sudah dipakai")
		case "uq_patients_nik":
			return response.Conflict("NIK sudah terdaftar pada pasien aktif lain")
		case "uq_patients_barcode":
			return response.Conflict("Nilai barcode sudah dipakai pasien lain")
		}
		return response.Conflict("Data bentrok dengan data yang sudah ada (" + name + ")")
	}
	return err
}

// ================================================================ CRUD pasien

func (s *service) List(ctx context.Context, q ListQuery) ([]PatientResponse, int64, error) {
	rows, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]PatientResponse, len(rows))
	for i := range rows {
		out[i] = toResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) Get(ctx context.Context, id int64) (*PatientResponse, error) {
	p, err := s.repo.Get(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	r := toResponse(p)
	return &r, nil
}

func (s *service) Create(ctx context.Context, req PatientRequest) (*PatientResponse, error) {
	birth, err := parseBirthDate(req.BirthDate)
	if err != nil {
		return nil, err
	}
	if err := s.ensureNIKFree(ctx, s.repo, clean(req.NIK), 0); err != nil {
		return nil, err
	}
	if !req.IgnoreDuplicates {
		dup, err := s.CheckDuplicates(ctx, DuplicateCheckRequest{
			FullName: req.FullName, BirthDate: req.BirthDate, Gender: req.Gender, NIK: req.NIK, BPJSCardNo: req.BPJSCardNo, Phone: req.Phone,
		})
		if err != nil {
			return nil, err
		}
		if len(dup.Matches) > 0 {
			return nil, &DuplicateError{Result: dup}
		}
	}

	var p Patient
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		applyRequest(&p, req, birth)
		p.Status = "AKTIF"
		if mrn := clean(req.MedicalRecordNo); mrn != nil {
			exists, err := repo.MRNExists(ctx, *mrn, 0)
			if err != nil {
				return err
			}
			if exists {
				return response.Conflict("No. RM " + *mrn + " sudah dipakai")
			}
			p.MedicalRecordNo = strings.ToUpper(*mrn)
		} else {
			// No. RM 8 digit; lewati nomor yang sudah terpakai oleh No. RM manual/hasil migrasi data lama.
			for attempt := 0; ; attempt++ {
				n, err := docnumber.Next(ctx, tx, "MRN", "")
				if err != nil {
					return err
				}
				candidate := fmt.Sprintf("%08d", n)
				exists, err := repo.MRNExists(ctx, candidate, 0)
				if err != nil {
					return err
				}
				if !exists {
					p.MedicalRecordNo = candidate
					break
				}
				if attempt >= 50 {
					return fmt.Errorf("gagal membuat No. RM unik setelah %d percobaan", attempt+1)
				}
			}
		}
		barcode := p.MedicalRecordNo
		p.BarcodeValue = &barcode
		if err := repo.Create(ctx, &p); err != nil {
			return uniqueToConflict(err)
		}
		// Pasien disimpan walau mirip pasien lain: catat sebagai kandidat untuk direview petugas rekam medis.
		if req.IgnoreDuplicates {
			if _, err := repo.InsertCandidates(ctx, p.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	r := toResponse(&p)
	return &r, nil
}

func (s *service) Update(ctx context.Context, id int64, req PatientRequest) (*PatientResponse, error) {
	birth, err := parseBirthDate(req.BirthDate)
	if err != nil {
		return nil, err
	}
	var p *Patient
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		var err error
		p, err = repo.Get(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if p.Status == "MERGED" {
			return response.Conflict("Pasien sudah di-merge ke No. RM lain dan tidak dapat diubah")
		}
		if p.Status == "AKTIF" {
			if err := s.ensureNIKFree(ctx, repo, clean(req.NIK), id); err != nil {
				return err
			}
		}
		if mrn := clean(req.MedicalRecordNo); mrn != nil && !strings.EqualFold(*mrn, p.MedicalRecordNo) {
			return response.Unprocessable("No. RM tidak dapat diubah", map[string]string{"medical_record_no": "No. RM bersifat permanen"})
		}
		applyRequest(p, req, birth)
		if err := repo.Save(ctx, p); err != nil {
			return uniqueToConflict(err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	r := toResponse(p)
	return &r, nil
}

func (s *service) SetStatus(ctx context.Context, id int64, status string) (*PatientResponse, error) {
	var p *Patient
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		var err error
		if p, err = repo.Get(ctx, id, true); err != nil {
			return notFoundOr(err)
		}
		if p.Status == "MERGED" {
			return response.Conflict("Status pasien hasil merge hanya dapat dikembalikan lewat pembatalan merge")
		}
		if status == "AKTIF" && p.NIK != nil {
			if err := s.ensureNIKFree(ctx, repo, p.NIK, id); err != nil {
				return err
			}
		}
		if err := repo.UpdateFields(ctx, id, map[string]any{"status": status}); err != nil {
			return uniqueToConflict(err)
		}
		p.Status = status
		return nil
	})
	if err != nil {
		return nil, err
	}
	r := toResponse(p)
	return &r, nil
}

func (s *service) MarkDeceased(ctx context.Context, id int64, req DeceasedRequest) (*PatientResponse, error) {
	at, err := parseDateTime(req.DeceasedAt)
	if err != nil {
		return nil, response.Unprocessable("Waktu meninggal tidak valid", map[string]string{"deceased_at": "Format YYYY-MM-DDTHH:MM"})
	}
	if at.After(time.Now().Add(5 * time.Minute)) {
		return nil, response.Unprocessable("Waktu meninggal tidak valid", map[string]string{"deceased_at": "Tidak boleh di masa depan"})
	}
	p, err := s.repo.Get(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if at.Before(p.BirthDate) {
		return nil, response.Unprocessable("Waktu meninggal tidak valid", map[string]string{"deceased_at": "Sebelum tanggal lahir"})
	}
	if err := s.repo.UpdateFields(ctx, id, map[string]any{"is_deceased": true, "deceased_at": at}); err != nil {
		return nil, err
	}
	p.IsDeceased, p.DeceasedAt = true, &at
	r := toResponse(p)
	return &r, nil
}

// parseDateTime menerima RFC3339 atau "YYYY-MM-DDTHH:MM" / "YYYY-MM-DD HH:MM" (waktu lokal).
func parseDateTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("format waktu tidak dikenal: %q", raw)
}

func (s *service) Delete(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if _, err := repo.Get(ctx, id, true); err != nil {
			return notFoundOr(err)
		}
		n, err := repo.CountRegistrations(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return response.Conflict("Pasien sudah memiliki riwayat kunjungan; nonaktifkan atau merge, jangan dihapus")
		}
		return repo.SoftDelete(ctx, id)
	})
}

// ================================================================ Duplikasi

func (s *service) CheckDuplicates(ctx context.Context, req DuplicateCheckRequest) (*DuplicateCheckResponse, error) {
	birth, err := response.ParseDate("birth_date", req.BirthDate)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.FindSimilar(ctx, req, birth, 10)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	patients, err := s.repo.GetMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*Patient, len(patients))
	for i := range patients {
		byID[patients[i].ID] = &patients[i]
	}
	out := &DuplicateCheckResponse{Matches: []DuplicateMatch{}, Warnings: []string{}}
	for _, r := range rows {
		p, ok := byID[r.ID]
		if !ok {
			continue
		}
		score, reasons := scoreMatch(r)
		out.Matches = append(out.Matches, DuplicateMatch{Patient: toResponse(p), Similarity: score, Reasons: reasons})
	}
	sort.SliceStable(out.Matches, func(i, j int) bool { return out.Matches[i].Similarity > out.Matches[j].Similarity })
	if nik := trimPtr(req.NIK); nik != "" {
		out.Warnings = append(out.Warnings, nikWarnings(nik, birth, req.Gender)...)
	}
	return out, nil
}

// scoreMatch memberi skor kemiripan 0-100 beserta alasannya.
func scoreMatch(r dupRow) (float64, []string) {
	reasons := []string{}
	if r.SameNIK {
		reasons = append(reasons, "NIK sama")
	}
	if r.SameBPJS {
		reasons = append(reasons, "No. BPJS sama")
	}
	if r.SameBirth {
		reasons = append(reasons, "Tanggal lahir sama")
	}
	if r.SameSex {
		reasons = append(reasons, "Jenis kelamin sama")
	}
	if r.SamePhone {
		reasons = append(reasons, "No. telepon sama")
	}
	reasons = append(reasons, fmt.Sprintf("Kemiripan nama %.0f%%", r.NameSim*100))
	var score float64
	switch {
	case r.SameNIK:
		score = 100
	case r.SameBPJS:
		score = 95
	default:
		score = r.NameSim * 60
		if r.SameBirth {
			score += 25
		}
		if r.SameSex {
			score += 5
		}
		if r.SamePhone {
			score += 10
		}
	}
	return math.Round(math.Min(score, 100)*100) / 100, reasons
}

func (s *service) ScanDuplicates(ctx context.Context) (*ScanResult, error) {
	n, err := s.repo.InsertCandidates(ctx, 0)
	if err != nil {
		return nil, err
	}
	return &ScanResult{NewCandidates: n}, nil
}

func candidateResponse(c *DuplicateCandidate) CandidateResponse {
	out := CandidateResponse{ID: c.ID, Similarity: c.Similarity, MatchReason: c.MatchReason, Status: c.Status,
		ReviewedAt: c.ReviewedAt, CreatedAt: c.CreatedAt}
	if c.PatientA != nil {
		out.PatientA = toResponse(c.PatientA)
	}
	if c.PatientB != nil {
		out.PatientB = toResponse(c.PatientB)
	}
	return out
}

func (s *service) ListCandidates(ctx context.Context, status string, patientID int64, page, perPage int) ([]CandidateResponse, int64, error) {
	rows, total, err := s.repo.ListCandidates(ctx, status, patientID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]CandidateResponse, len(rows))
	for i := range rows {
		out[i] = candidateResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) UpdateCandidateStatus(ctx context.Context, id int64, status string, userID int64) (*CandidateResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		c, err := repo.GetCandidate(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if c.Status == "DI_MERGE" {
			return response.Conflict("Kandidat sudah di-merge; batalkan merge bila keputusan perlu diubah")
		}
		fields := map[string]any{"status": status, "reviewed_at": time.Now()}
		if userID > 0 {
			fields["reviewed_by"] = userID
		}
		return repo.UpdateCandidate(ctx, id, fields)
	})
	if err != nil {
		return nil, err
	}
	c, err := s.repo.GetCandidate(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	a, _ := s.repo.GetUnscopedStatus(ctx, c.PatientAID)
	b, _ := s.repo.GetUnscopedStatus(ctx, c.PatientBID)
	c.PatientA, c.PatientB = a, b
	out := candidateResponse(c)
	return &out, nil
}

// ================================================================ Merge

// copyable adalah field demografi yang disalin dari pasien sumber bila kosong di pasien tujuan.
var copyable = []struct {
	col string
	get func(p *Patient) *string
}{
	{"nik", func(p *Patient) *string { return p.NIK }},
	{"bpjs_card_no", func(p *Patient) *string { return p.BPJSCardNo }},
	{"ihs_patient_id", func(p *Patient) *string { return p.IHSPatientID }},
	{"birth_place", func(p *Patient) *string { return p.BirthPlace }},
	{"blood_type", func(p *Patient) *string { return p.BloodType }},
	{"rhesus", func(p *Patient) *string { return p.Rhesus }},
	{"religion", func(p *Patient) *string { return p.Religion }},
	{"marital_status", func(p *Patient) *string { return p.MaritalStatus }},
	{"education", func(p *Patient) *string { return p.Education }},
	{"occupation", func(p *Patient) *string { return p.Occupation }},
	{"mother_name", func(p *Patient) *string { return p.MotherName }},
	{"address", func(p *Patient) *string { return p.Address }},
	{"rt", func(p *Patient) *string { return p.RT }},
	{"rw", func(p *Patient) *string { return p.RW }},
	{"village_name", func(p *Patient) *string { return p.VillageName }},
	{"district_name", func(p *Patient) *string { return p.DistrictName }},
	{"city_name", func(p *Patient) *string { return p.CityName }},
	{"province_name", func(p *Patient) *string { return p.ProvinceName }},
	{"postal_code", func(p *Patient) *string { return p.PostalCode }},
	{"phone", func(p *Patient) *string { return p.Phone }},
	{"whatsapp_no", func(p *Patient) *string { return p.WhatsappNo }},
	{"email", func(p *Patient) *string { return p.Email }},
	{"guardian_name", func(p *Patient) *string { return p.GuardianName }},
	{"guardian_relation", func(p *Patient) *string { return p.GuardianRelation }},
	{"guardian_phone", func(p *Patient) *string { return p.GuardianPhone }},
	{"photo_path", func(p *Patient) *string { return p.PhotoPath }},
	{"rfid_tag", func(p *Patient) *string { return p.RFIDTag }},
	{"allergy_summary", func(p *Patient) *string { return p.AllergySummary }},
}

func (s *service) Merge(ctx context.Context, req MergeRequest, userID int64) (*MergeLogResponse, error) {
	if req.SourcePatientID == req.TargetPatientID {
		return nil, response.Unprocessable("Pasien sumber dan tujuan tidak boleh sama", map[string]string{"target_patient_id": "Harus berbeda dari sumber"})
	}
	var logID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if err := repo.LockPair(ctx, req.SourcePatientID, req.TargetPatientID); err != nil {
			return err
		}
		src, err := repo.Get(ctx, req.SourcePatientID, false)
		if err != nil {
			return response.Unprocessable("Pasien sumber tidak ditemukan", map[string]string{"source_patient_id": "Tidak ditemukan"})
		}
		tgt, err := repo.Get(ctx, req.TargetPatientID, false)
		if err != nil {
			return response.Unprocessable("Pasien tujuan tidak ditemukan", map[string]string{"target_patient_id": "Tidak ditemukan"})
		}
		if src.Status == "MERGED" {
			return response.Conflict("Pasien sumber sudah di-merge sebelumnya")
		}
		if tgt.Status != "AKTIF" {
			return response.Conflict("Pasien tujuan harus berstatus AKTIF")
		}
		if req.CandidateID != nil {
			c, err := repo.GetCandidate(ctx, *req.CandidateID, true)
			if err != nil {
				return response.Unprocessable("Kandidat duplikat tidak ditemukan", map[string]string{"candidate_id": "Tidak ditemukan"})
			}
			pair := map[int64]bool{c.PatientAID: true, c.PatientBID: true}
			if !pair[src.ID] || !pair[tgt.ID] {
				return response.Unprocessable("Kandidat tidak sesuai dengan pasangan pasien", map[string]string{"candidate_id": "Pasangan berbeda"})
			}
		}

		moved := movedRecords{Tables: map[string][]int64{}, CopiedFields: map[string]*string{}, SourceStatus: src.Status}

		// 1) Nonaktifkan sumber lebih dulu agar indeks unik NIK (khusus status AKTIF) tidak bentrok saat NIK disalin.
		if err := repo.UpdateFields(ctx, src.ID, map[string]any{"status": "MERGED", "merged_into_id": tgt.ID}); err != nil {
			return err
		}

		// 2) Pindahkan seluruh data klinis/administrasi yang menunjuk ke pasien sumber.
		refs, err := repo.PatientRefs(ctx)
		if err != nil {
			return err
		}
		for _, ref := range refs {
			ids, err := repo.MoveRefs(ctx, ref, src.ID, tgt.ID)
			if err != nil {
				if name, ok := dberr.UniqueViolation(err); ok {
					return response.Conflict(fmt.Sprintf(
						"Merge dibatalkan: data %s milik kedua pasien bentrok (%s). Selesaikan data aktif ganda (mis. booking/admisi aktif) terlebih dahulu",
						ref.Table, name))
				}
				return err
			}
			if len(ids) > 0 {
				moved.Tables[ref.Table+"."+ref.Column] = ids
			}
		}

		// 3) Lengkapi field kosong pasien tujuan dari pasien sumber.
		fields := map[string]any{}
		for _, f := range copyable {
			sv, tv := f.get(src), f.get(tgt)
			if sv == nil || strings.TrimSpace(*sv) == "" {
				continue
			}
			if f.col == "allergy_summary" && tv != nil && strings.TrimSpace(*tv) != "" {
				if !strings.Contains(strings.ToLower(*tv), strings.ToLower(strings.TrimSpace(*sv))) {
					old := *tv
					moved.CopiedFields[f.col] = &old
					fields[f.col] = strings.TrimSpace(*tv) + "; " + strings.TrimSpace(*sv)
				}
				continue
			}
			if tv == nil || strings.TrimSpace(*tv) == "" {
				moved.CopiedFields[f.col] = tv
				fields[f.col] = *sv
			}
		}
		if src.IsDeceased && !tgt.IsDeceased {
			moved.CopiedFields["is_deceased"] = nil
			fields["is_deceased"] = true
			fields["deceased_at"] = src.DeceasedAt
		}
		if src.IsVIP && !tgt.IsVIP {
			moved.CopiedFields["is_vip"] = nil
			fields["is_vip"] = true
		}
		if err := repo.UpdateFields(ctx, tgt.ID, fields); err != nil {
			return uniqueToConflict(err)
		}

		raw, err := json.Marshal(moved)
		if err != nil {
			return err
		}
		rawStr := string(raw)
		reason := strings.TrimSpace(req.Reason)
		m := &MergeLog{SourcePatientID: src.ID, TargetPatientID: tgt.ID, Reason: &reason, MovedRecords: &rawStr, MergedAt: time.Now()}
		if userID > 0 {
			m.MergedBy = &userID
		}
		if err := repo.CreateMergeLog(ctx, m); err != nil {
			return err
		}
		logID = m.ID
		return repo.MarkPairMerged(ctx, src.ID, tgt.ID, userID)
	})
	if err != nil {
		return nil, err
	}
	return s.mergeLogResponse(ctx, logID)
}

func (s *service) Unmerge(ctx context.Context, logID int64) (*MergeLogResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		m, err := repo.GetMergeLog(ctx, logID, true)
		if err != nil {
			return notFoundOr(err)
		}
		if m.IsReverted {
			return response.Conflict("Merge ini sudah dibatalkan")
		}
		if err := repo.LockPair(ctx, m.SourcePatientID, m.TargetPatientID); err != nil {
			return err
		}
		src, err := repo.Get(ctx, m.SourcePatientID, false)
		if err != nil {
			return response.Conflict("Pasien sumber sudah tidak ada")
		}
		if src.Status != "MERGED" || src.MergedIntoID == nil || *src.MergedIntoID != m.TargetPatientID {
			return response.Conflict("Status pasien sumber sudah berubah sejak merge; pembatalan tidak dapat dilakukan")
		}
		var moved movedRecords
		if m.MovedRecords != nil {
			if err := json.Unmarshal([]byte(*m.MovedRecords), &moved); err != nil {
				return fmt.Errorf("moved_records rusak: %w", err)
			}
		}

		// Hanya kolom yang benar-benar ada di skema yang diproses (nama tabel tidak diambil mentah dari JSON).
		refs, err := repo.PatientRefs(ctx)
		if err != nil {
			return err
		}
		known := make(map[string]patientRef, len(refs))
		for _, r := range refs {
			known[r.Table+"."+r.Column] = r
		}
		for key, ids := range moved.Tables {
			ref, ok := known[key]
			if !ok {
				continue
			}
			if _, err := repo.RevertRefs(ctx, ref, ids, m.TargetPatientID, m.SourcePatientID); err != nil {
				if name, ok := dberr.UniqueViolation(err); ok {
					return response.Conflict(fmt.Sprintf("Pembatalan merge bentrok pada %s (%s)", ref.Table, name))
				}
				return err
			}
		}

		restore := map[string]any{}
		for col, old := range moved.CopiedFields {
			switch col {
			case "is_deceased":
				restore["is_deceased"] = false
				restore["deceased_at"] = nil
			case "is_vip":
				restore["is_vip"] = false
			default:
				valid := false
				for _, f := range copyable {
					if f.col == col {
						valid = true
						break
					}
				}
				if !valid {
					continue
				}
				if old == nil {
					restore[col] = nil
				} else {
					restore[col] = *old
				}
			}
		}
		if err := repo.UpdateFields(ctx, m.TargetPatientID, restore); err != nil {
			return uniqueToConflict(err)
		}
		status := moved.SourceStatus
		if status == "" || status == "MERGED" {
			status = "AKTIF"
		}
		if err := repo.UpdateFields(ctx, src.ID, map[string]any{"status": status, "merged_into_id": nil}); err != nil {
			return uniqueToConflict(err)
		}
		if err := repo.UpdateMergeLog(ctx, m.ID, map[string]any{"is_reverted": true, "reverted_at": time.Now()}); err != nil {
			return err
		}
		lo, hi := m.SourcePatientID, m.TargetPatientID
		if lo > hi {
			lo, hi = hi, lo
		}
		return tx.WithContext(ctx).Model(&DuplicateCandidate{}).
			Where("patient_a_id = ? AND patient_b_id = ?", lo, hi).
			Updates(map[string]any{"status": "DITUNDA"}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.mergeLogResponse(ctx, logID)
}

func toMergeLogResponse(m *MergeLog) MergeLogResponse {
	out := MergeLogResponse{ID: m.ID, Reason: m.Reason, MovedCount: map[string]int{}, MergedAt: m.MergedAt,
		IsReverted: m.IsReverted, RevertedAt: m.RevertedAt}
	if m.Source != nil {
		r := toResponse(m.Source)
		out.Source = &r
	}
	if m.Target != nil {
		r := toResponse(m.Target)
		out.Target = &r
	}
	if m.MovedRecords != nil {
		var moved movedRecords
		if json.Unmarshal([]byte(*m.MovedRecords), &moved) == nil {
			for k, ids := range moved.Tables {
				out.MovedCount[k] = len(ids)
			}
		}
	}
	return out
}

func (s *service) mergeLogResponse(ctx context.Context, id int64) (*MergeLogResponse, error) {
	m, err := s.repo.GetMergeLog(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	m.Source, _ = s.repo.GetUnscopedStatus(ctx, m.SourcePatientID)
	m.Target, _ = s.repo.GetUnscopedStatus(ctx, m.TargetPatientID)
	out := toMergeLogResponse(m)
	return &out, nil
}

func (s *service) ListMergeLogs(ctx context.Context, patientID int64, page, perPage int) ([]MergeLogResponse, int64, error) {
	rows, total, err := s.repo.ListMergeLogs(ctx, patientID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]MergeLogResponse, len(rows))
	for i := range rows {
		out[i] = toMergeLogResponse(&rows[i])
	}
	return out, total, nil
}

// ================================================================ Penjamin

func toInsuranceResponse(in *Insurance) InsuranceResponse {
	today := response.Today()
	valid := in.IsActive && (in.ValidFrom == nil || !in.ValidFrom.After(today)) && (in.ValidTo == nil || !in.ValidTo.Before(today))
	out := InsuranceResponse{ID: in.ID, CardNo: in.CardNo, PolicyNo: in.PolicyNo, MemberClass: in.MemberClass,
		HolderName: in.HolderName, Relation: in.Relation, ValidFrom: response.DatePtr(in.ValidFrom),
		ValidTo: response.DatePtr(in.ValidTo), IsPrimary: in.IsPrimary, IsActive: in.IsActive, IsValid: valid}
	if in.Payer != nil {
		out.Payer = &PayerBrief{ID: in.Payer.ID, Code: in.Payer.Code, Name: in.Payer.Name, PayerType: in.Payer.PayerType}
	}
	return out
}

func (s *service) ListInsurances(ctx context.Context, patientID int64) ([]InsuranceResponse, error) {
	if _, err := s.repo.Get(ctx, patientID, false); err != nil {
		return nil, notFoundOr(err)
	}
	rows, err := s.repo.ListInsurances(ctx, patientID)
	if err != nil {
		return nil, err
	}
	out := make([]InsuranceResponse, len(rows))
	for i := range rows {
		out[i] = toInsuranceResponse(&rows[i])
	}
	return out, nil
}

func (s *service) saveInsurance(ctx context.Context, patientID, id int64, req InsuranceRequest) (*InsuranceResponse, error) {
	from, err := response.ParseOptionalDate("valid_from", req.ValidFrom)
	if err != nil {
		return nil, err
	}
	to, err := response.ParseOptionalDate("valid_to", req.ValidTo)
	if err != nil {
		return nil, err
	}
	if from != nil && to != nil && to.Before(*from) {
		return nil, response.Unprocessable("Masa berlaku tidak valid", map[string]string{"valid_to": "Harus setelah tanggal mulai"})
	}
	cardNo := strings.TrimSpace(req.CardNo)
	var resultID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		p, err := repo.Get(ctx, patientID, true)
		if err != nil {
			return notFoundOr(err)
		}
		if p.Status == "MERGED" {
			return response.Conflict("Pasien sudah di-merge ke No. RM lain")
		}
		payer, err := repo.GetPayer(ctx, req.PayerID)
		if err != nil {
			return response.Unprocessable("Penjamin tidak ditemukan", map[string]string{"payer_id": "Tidak ditemukan"})
		}
		if payer.PayerType == "BPJS" && (len(cardNo) != 13 || digitsOnly(cardNo) != cardNo) {
			return response.Unprocessable("No. kartu BPJS harus 13 digit angka", map[string]string{"card_no": "13 digit angka"})
		}
		in := &Insurance{PatientID: patientID, IsActive: true}
		if id > 0 {
			if in, err = repo.GetInsurance(ctx, patientID, id); err != nil {
				return notFoundOr(err)
			}
		}
		in.PayerID, in.CardNo, in.PolicyNo, in.MemberClass = req.PayerID, cardNo, clean(req.PolicyNo), clean(req.MemberClass)
		in.HolderName, in.Relation, in.ValidFrom, in.ValidTo, in.IsPrimary = upperClean(req.HolderName), upperClean(req.Relation), from, to, req.IsPrimary
		if req.IsActive != nil {
			in.IsActive = *req.IsActive
		}
		in.Payer = nil
		if id > 0 {
			err = repo.SaveInsurance(ctx, in)
		} else {
			err = repo.CreateInsurance(ctx, in)
		}
		if err != nil {
			return err
		}
		if in.IsPrimary {
			if err := repo.ClearPrimaryInsurance(ctx, patientID, in.ID); err != nil {
				return err
			}
		}
		// Sinkronkan No. BPJS di master pasien bila belum terisi.
		if payer.PayerType == "BPJS" && p.BPJSCardNo == nil {
			if err := repo.UpdateFields(ctx, patientID, map[string]any{"bpjs_card_no": cardNo}); err != nil {
				return err
			}
		}
		resultID = in.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	in, err := s.repo.GetInsurance(ctx, patientID, resultID)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toInsuranceResponse(in)
	return &out, nil
}

func (s *service) CreateInsurance(ctx context.Context, patientID int64, req InsuranceRequest) (*InsuranceResponse, error) {
	return s.saveInsurance(ctx, patientID, 0, req)
}

func (s *service) UpdateInsurance(ctx context.Context, patientID, id int64, req InsuranceRequest) (*InsuranceResponse, error) {
	return s.saveInsurance(ctx, patientID, id, req)
}

func (s *service) DeleteInsurance(ctx context.Context, patientID, id int64) error {
	if _, err := s.repo.GetInsurance(ctx, patientID, id); err != nil {
		return notFoundOr(err)
	}
	return s.repo.DeleteInsurance(ctx, id)
}

func (s *service) ListPayers(ctx context.Context, payerType string) ([]PayerBrief, error) {
	rows, err := s.repo.ListPayers(ctx, payerType)
	if err != nil {
		return nil, err
	}
	out := make([]PayerBrief, len(rows))
	for i, p := range rows {
		out[i] = PayerBrief{ID: p.ID, Code: p.Code, Name: p.Name, PayerType: p.PayerType}
	}
	return out, nil
}

// ================================================================ OCR

var (
	reNIK        = regexp.MustCompile(`(?i)\bNIK\b\s*[:;]?\s*([0-9OoIl|\s]{16,24})`)
	reNIKBare    = regexp.MustCompile(`\b(\d{16})\b`)
	reBPJS       = regexp.MustCompile(`\b(\d{13})\b`)
	reName       = regexp.MustCompile(`(?im)^\s*Nama(?:\s+Peserta)?\s*[:;]?\s*(.+)$`)
	reBirth      = regexp.MustCompile(`(?im)^\s*Tempat\s*/?\s*Tgl\.?\s*Lahir\s*[:;]?\s*(.+)$`)
	reBirthOnly  = regexp.MustCompile(`(?i)(?:Tgl\.?|Tanggal)\s*Lahir\s*[:;]?\s*(\d{1,2}[-/. ]\d{1,2}[-/. ]\d{4})`)
	reGender     = regexp.MustCompile(`(?i)Jenis\s*Kelamin\s*[:;]?\s*(LAKI[\s-]*LAKI|PEREMPUAN|PRIA|WANITA)`)
	reBlood      = regexp.MustCompile(`(?i)Gol\.?\s*Darah\s*[:;]?\s*(AB|A|B|O)\b`)
	reAddress    = regexp.MustCompile(`(?im)^\s*Alamat\s*[:;]?\s*(.+)$`)
	reRTRW       = regexp.MustCompile(`(?i)RT\s*/\s*RW\s*[:;]?\s*(\d{1,3})\s*/\s*(\d{1,3})`)
	reVillage    = regexp.MustCompile(`(?im)^\s*Kel\s*/?\s*Desa\s*[:;]?\s*(.+)$`)
	reDistrict   = regexp.MustCompile(`(?im)^\s*Kecamatan\s*[:;]?\s*(.+)$`)
	reReligion   = regexp.MustCompile(`(?im)^\s*Agama\s*[:;]?\s*(.+)$`)
	reMarital    = regexp.MustCompile(`(?im)^\s*Status\s*Perkawinan\s*[:;]?\s*(.+)$`)
	reOccupation = regexp.MustCompile(`(?im)^\s*Pekerjaan\s*[:;]?\s*(.+)$`)
	reNation     = regexp.MustCompile(`(?im)^\s*Kewarganegaraan\s*[:;]?\s*([A-Za-z]+)`)
	reProvince   = regexp.MustCompile(`(?im)^\s*PROVINSI\s+(.+)$`)
	reCity       = regexp.MustCompile(`(?im)^\s*((?:KOTA|KABUPATEN)\s+.+)$`)
	reDate       = regexp.MustCompile(`(\d{1,2})[-/. ](\d{1,2})[-/. ](\d{4})`)
	// Label kolom lain yang sering ikut terbaca dalam satu baris hasil OCR.
	reTrailLabel = regexp.MustCompile(`(?i)\s+(Gol\.?\s*Darah|Berlaku\s*Hingga|Jenis\s*Kelamin)\b.*$`)
)

func ocrValue(s string) string {
	s = reTrailLabel.ReplaceAllString(s, "")
	s = strings.Trim(strings.TrimSpace(s), ":;-")
	return strings.ToUpper(strings.Join(strings.Fields(s), " "))
}

func ocrDigits(s string) string {
	r := strings.NewReplacer("O", "0", "o", "0", "I", "1", "l", "1", "|", "1", " ", "", "\t", "")
	return digitsOnly(r.Replace(s))
}

func ocrDate(s string) (string, bool) {
	m := reDate.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	t, err := time.ParseInLocation("2-1-2006", m[1]+"-"+m[2]+"-"+m[3], time.Local)
	if err != nil {
		return "", false
	}
	return t.Format("2006-01-02"), true
}

func (s *service) ParseOCR(req OCRParseRequest) OCRParseResponse {
	return parseOCR(req.DocType, req.RawText)
}

func parseOCR(docType, raw string) OCRParseResponse {
	text := strings.ReplaceAll(raw, "\r", "")
	f := map[string]string{}
	set := func(key string, re *regexp.Regexp, group int) {
		if m := re.FindStringSubmatch(text); m != nil && len(m) > group {
			if v := ocrValue(m[group]); v != "" {
				f[key] = v
			}
		}
	}

	if m := reNIK.FindStringSubmatch(text); m != nil {
		if d := ocrDigits(m[1]); len(d) >= 16 {
			f["nik"] = d[:16]
		}
	}
	if _, ok := f["nik"]; !ok && docType != "KARTU_BPJS" {
		if m := reNIKBare.FindStringSubmatch(text); m != nil {
			f["nik"] = m[1]
		}
	}
	set("full_name", reName, 1)

	if m := reBirth.FindStringSubmatch(text); m != nil {
		v := m[1]
		if i := strings.LastIndex(v, ","); i >= 0 {
			if place := ocrValue(v[:i]); place != "" {
				f["birth_place"] = place
			}
		}
		if d, ok := ocrDate(v); ok {
			f["birth_date"] = d
		}
	}
	if _, ok := f["birth_date"]; !ok {
		if m := reBirthOnly.FindStringSubmatch(text); m != nil {
			if d, ok := ocrDate(m[1]); ok {
				f["birth_date"] = d
			}
		}
	}

	var expected []string
	switch docType {
	case "KTP":
		if m := reGender.FindStringSubmatch(text); m != nil {
			g := strings.ToUpper(m[1])
			if strings.HasPrefix(g, "PEREMPUAN") || strings.HasPrefix(g, "WANITA") {
				f["gender"] = "P"
			} else {
				f["gender"] = "L"
			}
		}
		if m := reBlood.FindStringSubmatch(text); m != nil {
			f["blood_type"] = strings.ToUpper(m[1])
		}
		set("address", reAddress, 1)
		if m := reRTRW.FindStringSubmatch(text); m != nil {
			f["rt"] = strings.Repeat("0", 3-len(m[1])) + m[1]
			f["rw"] = strings.Repeat("0", 3-len(m[2])) + m[2]
		}
		set("village_name", reVillage, 1)
		set("district_name", reDistrict, 1)
		set("religion", reReligion, 1)
		set("marital_status", reMarital, 1)
		set("occupation", reOccupation, 1)
		set("nationality", reNation, 1)
		set("province_name", reProvince, 1)
		set("city_name", reCity, 1)
		expected = []string{"nik", "full_name", "birth_place", "birth_date", "gender", "address", "rt", "rw",
			"village_name", "district_name", "religion", "marital_status", "occupation", "province_name", "city_name"}
		// Jenis kelamin dapat diturunkan dari NIK bila tidak terbaca.
		if _, ok := f["gender"]; !ok {
			if nik, ok := f["nik"]; ok {
				var dd int
				if _, err := fmt.Sscanf(nik[6:8], "%2d", &dd); err == nil {
					if dd > 40 {
						f["gender"] = "P"
					} else {
						f["gender"] = "L"
					}
				}
			}
		}
	case "KARTU_BPJS":
		for _, m := range reBPJS.FindAllStringSubmatch(text, -1) {
			if f["nik"] == "" || !strings.Contains(f["nik"], m[1]) {
				f["bpjs_card_no"] = m[1]
				break
			}
		}
		expected = []string{"bpjs_card_no", "full_name", "birth_date"}
	default:
		expected = []string{"nik", "full_name", "birth_date"}
	}

	var missing []string
	found := 0
	for _, k := range expected {
		if _, ok := f[k]; ok {
			found++
		} else {
			missing = append(missing, k)
		}
	}
	if missing == nil {
		missing = []string{}
	}
	conf := 0.0
	if len(expected) > 0 {
		conf = math.Round(float64(found)/float64(len(expected))*10000) / 100
	}
	return OCRParseResponse{Fields: f, Confidence: conf, Missing: missing}
}

func toOCRResponse(d *OCRDocument) OCRDocumentResponse {
	out := OCRDocumentResponse{ID: d.ID, PatientID: d.PatientID, DocType: d.DocType, FilePath: d.FilePath,
		Fields: map[string]string{}, Confidence: d.Confidence, Status: d.Status, CreatedAt: d.CreatedAt}
	if d.ParsedData != nil {
		_ = json.Unmarshal([]byte(*d.ParsedData), &out.Fields)
	}
	return out
}

func (s *service) SaveOCR(ctx context.Context, patientID int64, req OCRSaveRequest, userID int64) (*OCRDocumentResponse, error) {
	if _, err := s.repo.Get(ctx, patientID, false); err != nil {
		return nil, notFoundOr(err)
	}
	path := "manual-input"
	if req.AttachmentID != nil {
		p, err := s.repo.AttachmentPath(ctx, *req.AttachmentID, "patients", patientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, response.Unprocessable("Lampiran tidak ditemukan untuk pasien ini", map[string]string{"attachment_id": "Tidak ditemukan"})
			}
			return nil, err
		}
		path = p
	}
	fields := req.Fields
	if fields == nil {
		fields = map[string]string{}
	}
	raw, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	rawStr := string(raw)
	d := &OCRDocument{PatientID: &patientID, DocType: req.DocType, FilePath: path, RawText: clean(req.RawText),
		ParsedData: &rawStr, Confidence: req.Confidence, Status: "DIVERIFIKASI"}
	if d.Confidence != nil && (*d.Confidence < 0 || *d.Confidence > 100) {
		return nil, response.Unprocessable("Confidence harus 0-100", map[string]string{"confidence": "0-100"})
	}
	if userID > 0 {
		d.CreatedBy = &userID
	}
	if err := s.repo.CreateOCR(ctx, d); err != nil {
		return nil, err
	}
	out := toOCRResponse(d)
	return &out, nil
}

func (s *service) ListOCR(ctx context.Context, patientID int64) ([]OCRDocumentResponse, error) {
	rows, err := s.repo.ListOCR(ctx, patientID)
	if err != nil {
		return nil, err
	}
	out := make([]OCRDocumentResponse, len(rows))
	for i := range rows {
		out[i] = toOCRResponse(&rows[i])
	}
	return out, nil
}

// ================================================================ Gelang

// bandMeaning adalah arti warna gelang sesuai standar keselamatan pasien.
var bandMeaning = map[string]string{
	"BIRU":   "Identitas pasien laki-laki",
	"PINK":   "Identitas pasien perempuan",
	"PUTIH":  "Identitas pasien (jenis kelamin belum dapat ditentukan)",
	"MERAH":  "Penanda alergi",
	"KUNING": "Penanda risiko jatuh",
	"UNGU":   "Penanda Do Not Resuscitate (DNR)",
	"HIJAU":  "Penanda alergi lateks",
}

func (s *service) PrintWristband(ctx context.Context, patientID int64, req WristbandRequest, userID int64) (*WristbandResponse, error) {
	var (
		p *Patient
		w Wristband
	)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		var err error
		if p, err = repo.Get(ctx, patientID, true); err != nil {
			return notFoundOr(err)
		}
		if p.Status != "AKTIF" {
			return response.Conflict("Gelang hanya dapat dicetak untuk pasien berstatus AKTIF")
		}
		if req.RegistrationID != nil {
			ok, err := repo.RegistrationBelongs(ctx, *req.RegistrationID, patientID)
			if err != nil {
				return err
			}
			if !ok {
				return response.Unprocessable("Registrasi bukan milik pasien ini", map[string]string{"registration_id": "Tidak sesuai"})
			}
		}
		if req.BandColor == "MERAH" && trimPtr(p.AllergySummary) == "" {
			return response.Unprocessable("Gelang merah (alergi) membutuhkan data alergi pasien", map[string]string{"band_color": "Isi ringkasan alergi pasien terlebih dahulu"})
		}
		barcode := trimPtr(p.BarcodeValue)
		fields := map[string]any{}
		if barcode == "" {
			barcode = p.MedicalRecordNo
			fields["barcode_value"] = barcode
		}
		rfid := clean(req.RFIDTag)
		if rfid == nil {
			rfid = p.RFIDTag
		} else if trimPtr(p.RFIDTag) != *rfid {
			fields["rfid_tag"] = *rfid
		}
		if err := repo.UpdateFields(ctx, patientID, fields); err != nil {
			return uniqueToConflict(err)
		}
		n, err := repo.CountWristbands(ctx, patientID, req.RegistrationID)
		if err != nil {
			return err
		}
		color := req.BandColor
		w = Wristband{PatientID: patientID, RegistrationID: req.RegistrationID, BarcodeValue: barcode, RFIDTag: rfid,
			BandColor: &color, PrintedAt: time.Now(), PrintCount: int(n) + 1}
		if userID > 0 {
			w.PrintedBy = &userID
		}
		p.BarcodeValue, p.RFIDTag = &barcode, rfid
		return repo.CreateWristband(ctx, &w)
	})
	if err != nil {
		return nil, err
	}
	age, _ := ageString(p.BirthDate)
	return &WristbandResponse{
		ID: w.ID, MedicalRecordNo: p.MedicalRecordNo, FullName: p.FullName, Gender: p.Gender,
		BirthDate: response.DateString(p.BirthDate), Age: age, BarcodeValue: w.BarcodeValue, RFIDTag: w.RFIDTag,
		BandColor: *w.BandColor, BandMeaning: bandMeaning[*w.BandColor], AllergySummary: p.AllergySummary,
		PrintCount: w.PrintCount, PrintedAt: w.PrintedAt,
	}, nil
}

// ================================================================ Riwayat

func (s *service) Visits(ctx context.Context, patientID int64, page, perPage int) ([]VisitSummary, int64, error) {
	if _, err := s.repo.GetUnscopedStatus(ctx, patientID); err != nil {
		return nil, 0, notFoundOr(err)
	}
	rows, total, err := s.repo.VisitHistory(ctx, patientID, page, perPage)
	if rows == nil {
		rows = []VisitSummary{}
	}
	return rows, total, err
}

// statusFromHTTP dipakai controller untuk menulis kode 409 duplikasi.
const statusDuplicate = http.StatusConflict

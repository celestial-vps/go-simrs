package emr_clinical

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/internal/modules/queue"
	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// TicketIssuer menerbitkan tiket antrean tahap berikutnya (queue.Service).
type TicketIssuer interface {
	IssueTicket(ctx context.Context, tx *gorm.DB, in queue.IssueInput) (*queue.Ticket, error)
}

// Service adalah logika bisnis RME.
type Service interface {
	Worklist(ctx context.Context, q WorklistQuery) ([]WorklistItem, int64, error)
	Context(ctx context.Context, registrationID, userID int64) (*Context, error)
	Templates(ctx context.Context) ([]TemplateRow, error)

	Allergies(ctx context.Context, patientID int64) ([]AllergyRow, error)
	AddAllergy(ctx context.Context, patientID int64, req AllergyRequest, userID int64) (*AllergyRow, error)
	DeleteAllergy(ctx context.Context, patientID, id int64) error

	Vitals(ctx context.Context, registrationID int64) ([]VitalRow, error)
	AddVital(ctx context.Context, registrationID int64, req VitalRequest, userID int64) (*VitalRow, error)

	Assessments(ctx context.Context, registrationID int64) ([]AssessmentRow, error)
	SaveAssessment(ctx context.Context, registrationID int64, req AssessmentRequest, userID int64) (*AssessmentRow, error)

	CPPTs(ctx context.Context, registrationID int64, entryType string) ([]CPPTRow, error)
	AddCPPT(ctx context.Context, registrationID int64, req CPPTRequest, userID int64) (*CPPTRow, error)
	UpdateCPPT(ctx context.Context, id int64, req CPPTRequest, userID int64) (*CPPTRow, error)
	SignCPPT(ctx context.Context, id, userID int64) (*CPPTRow, error)

	Supervisions(ctx context.Context, userID int64, status string, all bool, page, perPage int) ([]SupervisionRow, int64, error)
	Verify(ctx context.Context, id int64, req VerifyRequest, userID int64) (*SupervisionRow, error)

	Diagnoses(ctx context.Context, registrationID int64) ([]DiagnosisRow, error)
	AddDiagnosis(ctx context.Context, registrationID int64, req DiagnosisRequest, userID int64) ([]DiagnosisRow, error)
	DeleteDiagnosis(ctx context.Context, registrationID, id int64) error
	ICD10(ctx context.Context, search string) ([]CodeRow, error)
	ICD9(ctx context.Context, search string) ([]CodeRow, error)
	Procedures(ctx context.Context, registrationID int64) ([]ProcedureRow, error)
	AddProcedure(ctx context.Context, registrationID int64, req ProcedureRequest, userID int64) ([]ProcedureRow, error)
	CancelProcedure(ctx context.Context, registrationID, id int64) error

	Odontogram(ctx context.Context, registrationID int64) ([]OdontogramRow, error)
	SaveOdontogram(ctx context.Context, registrationID int64, req OdontogramRequest, userID int64) ([]OdontogramRow, error)
	Refraction(ctx context.Context, registrationID int64) (*Refraction, error)
	SaveRefraction(ctx context.Context, registrationID int64, req RefractionRequest, userID int64) (*Refraction, error)
	Growth(ctx context.Context, registrationID int64) ([]GrowthRow, error)
	AddGrowth(ctx context.Context, registrationID int64, req GrowthRequest, userID int64) ([]GrowthRow, error)
	Partograph(ctx context.Context, registrationID int64) ([]Partograph, error)
	AddPartograph(ctx context.Context, registrationID int64, req PartographRequest, userID int64) ([]Partograph, error)

	Consults(ctx context.Context, registrationID int64, inbox bool, userID int64, status string) ([]ConsultRow, error)
	RequestConsult(ctx context.Context, registrationID int64, req ConsultRequest, userID int64) ([]ConsultRow, error)
	AnswerConsult(ctx context.Context, id int64, req ConsultAnswerRequest, userID int64) error
	Letters(ctx context.Context, registrationID int64) ([]LetterRow, error)
	CreateLetter(ctx context.Context, registrationID int64, req LetterRequest, userID int64) ([]LetterRow, error)

	Drugs(ctx context.Context, search string) ([]DrugRow, error)
	CheckRx(ctx context.Context, registrationID int64, req RxRequest) ([]CDSSAlert, error)
	Prescriptions(ctx context.Context, registrationID int64) ([]RxRow, error)
	CreatePrescription(ctx context.Context, registrationID int64, req RxRequest, userID int64) (*RxRow, error)
	CancelPrescription(ctx context.Context, id, userID int64) error

	Resume(ctx context.Context, registrationID int64) (*ResumeRow, error)
	SaveResume(ctx context.Context, registrationID int64, req ResumeRequest, userID int64) (*ResumeRow, error)

	StartNurse(ctx context.Context, registrationID int64) error
	NurseDone(ctx context.Context, registrationID int64) error
	StartExam(ctx context.Context, registrationID int64) error
	FinishExam(ctx context.Context, registrationID int64, req FinishRequest) error
}

type service struct {
	db     *gorm.DB
	repo   Repository
	queues TicketIssuer
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository, queues TicketIssuer) Service {
	return &service{db: db, repo: repo, queues: queues}
}

func (s *service) staff(ctx context.Context, userID int64) (*clinical.Staff, error) {
	return clinical.CurrentStaff(ctx, s.db, userID)
}

// openRegistration membaca registrasi dan menolak kunjungan batal.
func (s *service) openRegistration(ctx context.Context, db *gorm.DB, id int64, lock bool) (*clinical.Registration, error) {
	reg, err := clinical.GetRegistration(ctx, db, id, lock)
	if err != nil {
		return nil, err
	}
	return reg, reg.EnsureOpen()
}

func ageText(birth time.Time) string {
	now := time.Now()
	y := now.Year() - birth.Year()
	m := int(now.Month()) - int(birth.Month())
	if now.Day() < birth.Day() {
		m--
	}
	if m < 0 {
		y--
		m += 12
	}
	if y <= 0 {
		days := int(now.Sub(birth).Hours() / 24)
		if m == 0 {
			return fmt.Sprintf("%d hr", days)
		}
		return fmt.Sprintf("%d bl", m)
	}
	return fmt.Sprintf("%d th %d bl", y, m)
}

// specialtyOf menentukan widget khusus workspace dari kode template poli.
func specialtyOf(code string) string {
	switch code {
	case "ODONTOGRAM":
		return "GIGI"
	case "REFRAKSI_MATA":
		return "MATA"
	case "ASESMEN_ANAK_TUMBUH_KEMBANG":
		return "ANAK"
	case "ASESMEN_OBGYN", "PARTOGRAF":
		return "OBGYN"
	case "STATUS_LOKALIS_KULIT":
		return "KULIT"
	case "STATUS_LOKALIS_BEDAH":
		return "BEDAH"
	case "ENDOSKOPI_THT":
		return "THT"
	}
	return "UMUM"
}

func templateRow(t *Template) *TemplateRow {
	if t == nil {
		return nil
	}
	return &TemplateRow{ID: t.ID, Code: t.Code, Name: t.Name, AssessorType: t.AssessorType, Version: t.Version, FormSchema: json.RawMessage(t.FormSchema)}
}

// ================================================================ Worklist & konteks

func (s *service) Worklist(ctx context.Context, q WorklistQuery) ([]WorklistItem, int64, error) {
	rows, total, err := s.repo.Worklist(ctx, q)
	if rows == nil {
		rows = []WorklistItem{}
	}
	return rows, total, err
}

func (s *service) Context(ctx context.Context, registrationID, userID int64) (*Context, error) {
	item, err := s.repo.WorklistItem(ctx, registrationID)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	out := &Context{Registration: *item, Age: ageText(item.BirthDate), SupervisorID: item.DoctorID, Specialty: "UMUM"}
	if out.BloodType, out.AllergySummary, err = s.repo.PatientExtras(ctx, item.PatientID); err != nil {
		return nil, err
	}
	if out.Allergies, err = s.repo.Allergies(ctx, item.PatientID); err != nil {
		return nil, err
	}
	if out.Allergies == nil {
		out.Allergies = []AllergyRow{}
	}
	if v, err := s.repo.Vitals(ctx, registrationID, 1); err == nil && len(v) > 0 {
		v[0].Warnings = vitalWarnings(&v[0])
		out.LatestVital = &v[0]
	} else if err != nil {
		return nil, err
	}
	if t, err := s.repo.Template(ctx, "ASESMEN_PERAWAT_AWAL"); err == nil {
		out.NurseTemplate = templateRow(t)
	}
	code := "ASESMEN_DOKTER_UMUM"
	if item.PolyclinicID != nil {
		if c, err := s.repo.PolyclinicTemplateCode(ctx, *item.PolyclinicID); err == nil && c != "" {
			code = c
		}
	}
	if t, err := s.repo.Template(ctx, code); err == nil {
		out.DoctorTemplate = templateRow(t)
		out.Specialty = specialtyOf(code)
	} else if t, err := s.repo.Template(ctx, "ASESMEN_DOKTER_UMUM"); err == nil {
		out.DoctorTemplate = templateRow(t)
	}
	if out.PreviousVisits, err = s.repo.PreviousVisits(ctx, item.PatientID, registrationID); err != nil {
		return nil, err
	}
	if out.PreviousVisits == nil {
		out.PreviousVisits = []PreviousVisit{}
	}
	if out.AdmissionID, err = s.repo.ActiveAdmission(ctx, registrationID); err != nil {
		return nil, err
	}
	if st, err := s.staff(ctx, userID); err == nil {
		out.Staff = StaffInfo{EmployeeID: st.EmployeeID, DoctorID: st.DoctorID, Name: st.FullName, Profession: st.DisplayProfession(), IsTrainee: st.IsTrainee()}
	}
	return out, nil
}

func (s *service) Templates(ctx context.Context) ([]TemplateRow, error) { return s.repo.Templates(ctx) }

// ================================================================ Alergi

func (s *service) Allergies(ctx context.Context, patientID int64) ([]AllergyRow, error) {
	rows, err := s.repo.Allergies(ctx, patientID)
	if rows == nil {
		rows = []AllergyRow{}
	}
	return rows, err
}

func (s *service) AddAllergy(ctx context.Context, patientID int64, req AllergyRequest, userID int64) (*AllergyRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	a := &Allergy{PatientID: patientID, AllergenType: req.AllergenType, DrugID: req.DrugID, AllergenName: strings.TrimSpace(req.AllergenName),
		Reaction: clinical.Clean(req.Reaction), Severity: req.Severity, VerifiedBy: &st.EmployeeID}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Table("patients").Where("id = ? AND deleted_at IS NULL", patientID).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return response.ErrNotFound
		}
		if err := s.repo.WithTx(tx).CreateAllergy(ctx, a); err != nil {
			return err
		}
		// Ringkasan alergi pada master pasien (dipakai gelang merah & CDSS lintas modul).
		return tx.Exec(`UPDATE patients SET allergy_summary = (SELECT string_agg(allergen_name || coalesce(' (' || reaction || ')',''), '; ' ORDER BY id)
			FROM patient_allergies WHERE patient_id = ? AND deleted_at IS NULL) WHERE id = ?`, patientID, patientID).Error
	})
	if err != nil {
		return nil, err
	}
	return &AllergyRow{ID: a.ID, AllergenType: a.AllergenType, DrugID: a.DrugID, AllergenName: a.AllergenName, Reaction: a.Reaction, Severity: a.Severity}, nil
}

func (s *service) DeleteAllergy(ctx context.Context, patientID, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		n, err := s.repo.WithTx(tx).DeleteAllergy(ctx, patientID, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return response.ErrNotFound
		}
		return tx.Exec(`UPDATE patients SET allergy_summary = (SELECT string_agg(allergen_name || coalesce(' (' || reaction || ')',''), '; ' ORDER BY id)
			FROM patient_allergies WHERE patient_id = ? AND deleted_at IS NULL) WHERE id = ?`, patientID, patientID).Error
	})
}

// ================================================================ Tanda vital

// vitalWarnings memberi peringatan nilai di luar batas aman dewasa (early warning sederhana).
func vitalWarnings(v *VitalRow) []string {
	w := []string{}
	chk := func(val *int16, low, high int16, label string) {
		if val == nil {
			return
		}
		if *val < low {
			w = append(w, fmt.Sprintf("%s rendah (%d)", label, *val))
		} else if *val > high {
			w = append(w, fmt.Sprintf("%s tinggi (%d)", label, *val))
		}
	}
	chk(v.Systolic, 90, 180, "Tekanan sistolik")
	chk(v.Diastolic, 50, 110, "Tekanan diastolik")
	chk(v.HeartRate, 50, 120, "Nadi")
	chk(v.RespiratoryRate, 10, 24, "Frekuensi napas")
	if v.SpO2 != nil && *v.SpO2 < 94 {
		w = append(w, fmt.Sprintf("SpO2 rendah (%d%%)", *v.SpO2))
	}
	if v.TemperatureC != nil {
		if v.TemperatureC.GreaterThanOrEqual(decimal.NewFromFloat(38)) {
			w = append(w, "Demam ("+v.TemperatureC.StringFixed(1)+" C)")
		} else if v.TemperatureC.LessThan(decimal.NewFromFloat(35.5)) {
			w = append(w, "Hipotermia ("+v.TemperatureC.StringFixed(1)+" C)")
		}
	}
	if v.GCSTotal != nil && *v.GCSTotal < 13 {
		w = append(w, fmt.Sprintf("Penurunan kesadaran (GCS %d)", *v.GCSTotal))
	}
	if v.PainScore != nil && *v.PainScore >= 7 {
		w = append(w, fmt.Sprintf("Nyeri berat (NRS %d)", *v.PainScore))
	}
	return w
}

func (s *service) Vitals(ctx context.Context, registrationID int64) ([]VitalRow, error) {
	rows, err := s.repo.Vitals(ctx, registrationID, 200)
	for i := range rows {
		rows[i].Warnings = vitalWarnings(&rows[i])
	}
	if rows == nil {
		rows = []VitalRow{}
	}
	return rows, err
}

func (s *service) AddVital(ctx context.Context, registrationID int64, req VitalRequest, userID int64) (*VitalRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("measured_at", req.MeasuredAt)
	if err != nil {
		return nil, err
	}
	if at.After(time.Now().Add(5 * time.Minute)) {
		return nil, response.Unprocessable("Waktu pengukuran di masa depan", map[string]string{"measured_at": "Tidak valid"})
	}
	if req.Systolic != nil && req.Diastolic != nil && *req.Diastolic >= *req.Systolic {
		return nil, response.Unprocessable("Diastolik harus lebih kecil dari sistolik", map[string]string{"diastolic": "Tidak valid"})
	}
	if req.TemperatureC != nil && (req.TemperatureC.LessThan(decimal.NewFromInt(25)) || req.TemperatureC.GreaterThan(decimal.NewFromInt(45))) {
		return nil, response.Unprocessable("Suhu tidak valid", map[string]string{"temperature_c": "25-45 C"})
	}
	v := &VitalSign{RegistrationID: reg.ID, PatientID: reg.PatientID, MeasuredAt: at, Systolic: req.Systolic, Diastolic: req.Diastolic,
		HeartRate: req.HeartRate, RespiratoryRate: req.RespiratoryRate, TemperatureC: req.TemperatureC, SpO2: req.SpO2, GCSEye: req.GCSEye,
		GCSVerbal: req.GCSVerbal, GCSMotor: req.GCSMotor, PainScore: req.PainScore, WeightKg: req.WeightKg, HeightCm: req.HeightCm,
		BloodGlucose: req.BloodGlucose, MeasuredBy: &st.EmployeeID}
	if err := s.repo.CreateVital(ctx, v); err != nil {
		return nil, err
	}
	rows, err := s.repo.Vitals(ctx, registrationID, 1)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	rows[0].Warnings = vitalWarnings(&rows[0])
	return &rows[0], nil
}

// ================================================================ Asesmen

func (s *service) Assessments(ctx context.Context, registrationID int64) ([]AssessmentRow, error) {
	rows, err := s.repo.Assessments(ctx, registrationID)
	if rows == nil {
		rows = []AssessmentRow{}
	}
	return rows, err
}

// validateAssessment memeriksa field wajib sesuai form_schema template.
func validateAssessment(schema string, data json.RawMessage) (map[string]any, error) {
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil || payload == nil {
		return nil, response.Unprocessable("Data asesmen harus berupa objek JSON", map[string]string{"data": "Tidak valid"})
	}
	var def struct {
		Sections []struct {
			Title  string `json:"title"`
			Fields []struct {
				Name     string `json:"name"`
				Label    string `json:"label"`
				Required bool   `json:"required"`
			} `json:"fields"`
		} `json:"sections"`
	}
	if err := json.Unmarshal([]byte(schema), &def); err != nil {
		return nil, err
	}
	missing := map[string]string{}
	for _, sec := range def.Sections {
		for _, f := range sec.Fields {
			if !f.Required {
				continue
			}
			v, ok := payload[f.Name]
			empty := !ok || v == nil
			switch x := v.(type) {
			case string:
				empty = strings.TrimSpace(x) == ""
			case []any:
				empty = len(x) == 0
			}
			if empty {
				missing["data."+f.Name] = f.Label + " wajib diisi"
			}
		}
	}
	if len(missing) > 0 {
		return payload, response.Unprocessable("Asesmen belum lengkap", missing)
	}
	return payload, nil
}

func (s *service) SaveAssessment(ctx context.Context, registrationID int64, req AssessmentRequest, userID int64) (*AssessmentRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	var savedID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, false)
		if err != nil {
			return err
		}
		t, err := repo.Template(ctx, req.TemplateCode)
		if err != nil {
			return response.Unprocessable("Template asesmen tidak ditemukan", map[string]string{"template_code": "Tidak ditemukan"})
		}
		if t.AssessorType == "DOKTER" && !st.IsDoctor() {
			return response.NewError(403, "Asesmen medis hanya dapat diisi dokter")
		}
		if req.Finalize {
			if _, err := validateAssessment(t.FormSchema, req.Data); err != nil {
				return err
			}
		} else if _, err := validateAssessment(`{"sections":[]}`, req.Data); err != nil {
			return err
		}
		a, err := repo.AssessmentByTemplate(ctx, reg.ID, t.ID, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if a == nil {
			a = &Assessment{RegistrationID: reg.ID, PatientID: reg.PatientID, TemplateID: t.ID, AssessorType: t.AssessorType, Status: "DRAFT"}
		}
		if a.Status == "FINAL" {
			// Koreksi asesmen final: versi lama ditandai DIKOREKSI, versi baru dibuat (jejak audit RME).
			if err := tx.Model(&Assessment{}).Where("id = ?", a.ID).Update("status", "DIKOREKSI").Error; err != nil {
				return err
			}
			a = &Assessment{RegistrationID: reg.ID, PatientID: reg.PatientID, TemplateID: t.ID, AssessorType: t.AssessorType, Status: "DRAFT"}
		}
		a.Data, a.AssessorID, a.AssessedAt = string(req.Data), &st.EmployeeID, time.Now()
		if req.Finalize {
			now := time.Now()
			a.Status, a.SignedAt = "FINAL", &now
		}
		if err := repo.SaveAssessment(ctx, a); err != nil {
			return err
		}
		savedID = a.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Assessments(ctx, registrationID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ID == savedID {
			return &rows[i], nil
		}
	}
	return nil, response.ErrNotFound
}

// ================================================================ CPPT

func (s *service) CPPTs(ctx context.Context, registrationID int64, entryType string) ([]CPPTRow, error) {
	rows, err := s.repo.CPPTs(ctx, registrationID, entryType)
	if rows == nil {
		rows = []CPPTRow{}
	}
	return rows, err
}

func soapEmpty(req CPPTRequest) bool {
	for _, p := range []*string{req.Subjective, req.Objective, req.Assessment, req.Plan, req.Instruction} {
		if clinical.Clean(p) != nil {
			return false
		}
	}
	return true
}

// signCPPT menandatangani entri: hash SOAP + penanda tangan + waktu.
func signCPPT(c *CPPT, signer int64) error {
	now := time.Now()
	hash, err := clinical.Sign(map[string]any{"s": c.Subjective, "o": c.Objective, "a": c.Assessment, "p": c.Plan, "i": c.Instruction,
		"reg": c.RegistrationID, "author": c.AuthorID, "at": c.EntryAt}, signer, now)
	if err != nil {
		return err
	}
	c.SignedBy, c.SignedAt, c.SignatureHash, c.Status = &signer, &now, &hash, "FINAL"
	return nil
}

func (s *service) supervisorFor(reg *clinical.Registration, requested *int64) (int64, error) {
	if requested != nil && *requested > 0 {
		return *requested, nil
	}
	if reg.DoctorID != nil {
		return *reg.DoctorID, nil
	}
	return 0, response.Unprocessable("Pilih DPJP supervisor untuk draf PPDS/Koas", map[string]string{"supervisor_id": "Wajib diisi"})
}

func (s *service) AddCPPT(ctx context.Context, registrationID int64, req CPPTRequest, userID int64) (*CPPTRow, error) {
	if soapEmpty(req) {
		return nil, response.Unprocessable("Isi minimal satu komponen SOAP", map[string]string{"subjective": "Wajib diisi"})
	}
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("entry_at", req.EntryAt)
	if err != nil {
		return nil, err
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, false)
		if err != nil {
			return err
		}
		entryType := req.EntryType
		if entryType == "" {
			entryType = "CPPT"
		}
		if entryType == "VISITE" && !st.IsDoctor() {
			return response.Unprocessable("Visite hanya dapat dicatat dokter", map[string]string{"entry_type": "Khusus dokter"})
		}
		c := &CPPT{RegistrationID: reg.ID, PatientID: reg.PatientID, EntryAt: at, EntryType: entryType, AuthorID: st.EmployeeID,
			Profession: st.DisplayProfession(), Subjective: clinical.Clean(req.Subjective), Objective: clinical.Clean(req.Objective),
			Assessment: clinical.Clean(req.Assessment), Plan: clinical.Clean(req.Plan), Instruction: clinical.Clean(req.Instruction), Status: "DRAFT"}
		if !st.IsTrainee() && !req.Draft {
			if err := signCPPT(c, st.EmployeeID); err != nil {
				return err
			}
		}
		if err := repo.SaveCPPT(ctx, c); err != nil {
			return err
		}
		if st.IsTrainee() {
			sup, err := s.supervisorFor(reg, req.SupervisorID)
			if err != nil {
				return err
			}
			scope := "ANAMNESIS_PEMERIKSAAN"
			if entryType == "VISITE" {
				scope = "VISITE"
			}
			if err := repo.CreateSupervision(ctx, &Supervision{RegistrationID: reg.ID, TraineeID: st.EmployeeID, SupervisorID: sup, Scope: scope,
				Status: "MENUNGGU", CPPTEntryID: &c.ID}); err != nil {
				return err
			}
		}
		id = c.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.repo.CPPTRow(ctx, id)
}

func (s *service) UpdateCPPT(ctx context.Context, id int64, req CPPTRequest, userID int64) (*CPPTRow, error) {
	if soapEmpty(req) {
		return nil, response.Unprocessable("Isi minimal satu komponen SOAP", map[string]string{"subjective": "Wajib diisi"})
	}
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		c, err := repo.GetCPPT(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if c.Status != "DRAFT" {
			return response.Conflict("CPPT yang sudah ditandatangani tidak dapat diubah; buat entri koreksi baru")
		}
		if c.AuthorID != st.EmployeeID {
			return response.NewError(403, "Hanya penulis yang dapat mengubah draf CPPT")
		}
		c.Subjective, c.Objective, c.Assessment = clinical.Clean(req.Subjective), clinical.Clean(req.Objective), clinical.Clean(req.Assessment)
		c.Plan, c.Instruction = clinical.Clean(req.Plan), clinical.Clean(req.Instruction)
		if err := repo.SaveCPPT(ctx, c); err != nil {
			return err
		}
		// Draf PPDS yang diminta revisi kembali masuk antrean verifikasi DPJP.
		if sup, err := repo.PendingSupervisionFor(ctx, &c.ID, nil); err == nil && sup.Status == "REVISI" {
			return repo.UpdateSupervision(ctx, sup.ID, map[string]any{"status": "MENUNGGU"})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.repo.CPPTRow(ctx, id)
}

func (s *service) SignCPPT(ctx context.Context, id, userID int64) (*CPPTRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	if st.IsTrainee() {
		return nil, response.NewError(403, "Draf PPDS/Koas ditandatangani DPJP melalui menu Supervisi")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		c, err := repo.GetCPPT(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if c.Status != "DRAFT" {
			return response.Conflict("CPPT sudah ditandatangani")
		}
		if c.AuthorID != st.EmployeeID {
			return response.NewError(403, "Hanya penulis yang dapat menandatangani CPPT ini")
		}
		if err := signCPPT(c, st.EmployeeID); err != nil {
			return err
		}
		return repo.SaveCPPT(ctx, c)
	})
	if err != nil {
		return nil, err
	}
	return s.repo.CPPTRow(ctx, id)
}

// ================================================================ Supervisi PPDS

func (s *service) Supervisions(ctx context.Context, userID int64, status string, all bool, page, perPage int) ([]SupervisionRow, int64, error) {
	var supervisor int64
	if !all {
		st, err := s.staff(ctx, userID)
		if err != nil {
			return nil, 0, err
		}
		if err := st.RequireDoctor(true); err != nil {
			return nil, 0, err
		}
		supervisor = *st.DoctorID
	}
	rows, total, err := s.repo.Supervisions(ctx, supervisor, status, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		if rows[i].CPPTEntryID != nil {
			rows[i].CPPT, _ = s.repo.CPPTRow(ctx, *rows[i].CPPTEntryID)
		}
		if rows[i].PrescriptionID != nil {
			rows[i].Prescription, _ = s.repo.RxRow(ctx, *rows[i].PrescriptionID)
		}
	}
	if rows == nil {
		rows = []SupervisionRow{}
	}
	return rows, total, nil
}

func (s *service) Verify(ctx context.Context, id int64, req VerifyRequest, userID int64) (*SupervisionRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(true); err != nil {
		return nil, err
	}
	notes := clinical.Clean(req.Notes)
	if req.Decision != "DISETUJUI" && notes == nil {
		return nil, response.Unprocessable("Catatan wajib diisi untuk revisi/penolakan", map[string]string{"notes": "Wajib diisi"})
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sup, err := repo.GetSupervision(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if sup.Status != "MENUNGGU" {
			return response.Conflict("Supervisi berstatus " + sup.Status)
		}
		if sup.SupervisorID != *st.DoctorID {
			return response.NewError(403, "Draf ini ditujukan kepada DPJP lain")
		}
		now := time.Now()
		fields := map[string]any{"status": req.Decision, "supervisor_notes": notes, "verified_by": st.EmployeeID}
		if req.Decision != "REVISI" {
			fields["verified_at"] = now
		}
		if sup.CPPTEntryID != nil {
			c, err := repo.GetCPPT(ctx, *sup.CPPTEntryID, true)
			if err != nil {
				return err
			}
			switch req.Decision {
			case "DISETUJUI":
				if v := clinical.Clean(req.Assessment); v != nil {
					c.Assessment = v
				}
				if v := clinical.Clean(req.Plan); v != nil {
					c.Plan = v
				}
				c.VerifiedBy, c.VerifiedAt = &st.EmployeeID, &now
				if err := signCPPT(c, st.EmployeeID); err != nil {
					return err
				}
				fields["signature_hash"] = *c.SignatureHash
			case "DITOLAK":
				c.Status = "DIKOREKSI"
			}
			if err := repo.SaveCPPT(ctx, c); err != nil {
				return err
			}
		}
		if sup.PrescriptionID != nil {
			p, err := repo.GetPrescription(ctx, *sup.PrescriptionID, true)
			if err != nil {
				return err
			}
			if p.Status == "DRAFT" {
				switch req.Decision {
				case "DISETUJUI":
					hash, err := clinical.Sign(map[string]any{"rx": p.RxNo, "reg": p.RegistrationID}, st.EmployeeID, now)
					if err != nil {
						return err
					}
					fields["signature_hash"] = hash
					// Resep disetujui atas nama DPJP dan diteruskan ke farmasi.
					if err := repo.UpdatePrescription(ctx, p.ID, map[string]any{"status": "DIORDER", "doctor_id": *st.DoctorID, "prescribed_at": now}); err != nil {
						return err
					}
				case "DITOLAK":
					if err := repo.UpdatePrescription(ctx, p.ID, map[string]any{"status": "BATAL"}); err != nil {
						return err
					}
				}
			}
		}
		return repo.UpdateSupervision(ctx, id, fields)
	})
	if err != nil {
		return nil, err
	}
	row, err := s.repo.SupervisionRow(ctx, id)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	if row.CPPTEntryID != nil {
		row.CPPT, _ = s.repo.CPPTRow(ctx, *row.CPPTEntryID)
	}
	if row.PrescriptionID != nil {
		row.Prescription, _ = s.repo.RxRow(ctx, *row.PrescriptionID)
	}
	return row, nil
}

// ================================================================ Diagnosis & tindakan

func (s *service) Diagnoses(ctx context.Context, registrationID int64) ([]DiagnosisRow, error) {
	rows, err := s.repo.Diagnoses(ctx, registrationID)
	if rows == nil {
		rows = []DiagnosisRow{}
	}
	return rows, err
}

func (s *service) AddDiagnosis(ctx context.Context, registrationID int64, req DiagnosisRequest, userID int64) ([]DiagnosisRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !st.IsDoctor() {
		return nil, response.NewError(403, "Diagnosis medis ditegakkan oleh dokter")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		ok, err := repo.CodeExists(ctx, "icd10_codes", req.ICD10ID)
		if err != nil {
			return err
		}
		if !ok {
			return response.Unprocessable("Kode ICD-10 tidak ditemukan", map[string]string{"icd10_id": "Tidak ditemukan"})
		}
		if req.DiagnosisType == "PRIMER" {
			has, err := repo.HasPrimary(ctx, reg.ID, 0)
			if err != nil {
				return err
			}
			if has {
				return response.Conflict("Diagnosis primer sudah ada; hapus atau ubah yang lama menjadi sekunder")
			}
		}
		caseType := req.CaseType
		if caseType == "" {
			had, err := repo.PatientHadDiagnosis(ctx, reg.PatientID, req.ICD10ID, reg.ID)
			if err != nil {
				return err
			}
			caseType = map[bool]string{true: "LAMA", false: "BARU"}[had]
		}
		return repo.CreateDiagnosis(ctx, &Diagnosis{RegistrationID: reg.ID, PatientID: reg.PatientID, ICD10ID: req.ICD10ID, DiagnosisType: req.DiagnosisType,
			CaseType: caseType, Notes: clinical.Clean(req.Notes), DiagnosedBy: &st.EmployeeID, DiagnosedAt: time.Now()})
	})
	if err != nil {
		return nil, err
	}
	return s.Diagnoses(ctx, registrationID)
}

func (s *service) DeleteDiagnosis(ctx context.Context, registrationID, id int64) error {
	n, err := s.repo.DeleteDiagnosis(ctx, registrationID, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return response.ErrNotFound
	}
	return nil
}

func (s *service) ICD10(ctx context.Context, search string) ([]CodeRow, error) {
	rows, err := s.repo.ICD10(ctx, strings.TrimSpace(search), 30)
	if rows == nil {
		rows = []CodeRow{}
	}
	return rows, err
}

func (s *service) ICD9(ctx context.Context, search string) ([]CodeRow, error) {
	rows, err := s.repo.ICD9(ctx, strings.TrimSpace(search), 30)
	if rows == nil {
		rows = []CodeRow{}
	}
	return rows, err
}

func (s *service) Procedures(ctx context.Context, registrationID int64) ([]ProcedureRow, error) {
	rows, err := s.repo.Procedures(ctx, registrationID)
	if rows == nil {
		rows = []ProcedureRow{}
	}
	return rows, err
}

func (s *service) AddProcedure(ctx context.Context, registrationID int64, req ProcedureRequest, userID int64) ([]ProcedureRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("performed_at", req.PerformedAt)
	if err != nil {
		return nil, err
	}
	qty := decimal.NewFromInt(1)
	if req.Quantity != nil {
		if !req.Quantity.IsPositive() {
			return nil, response.Unprocessable("Jumlah harus lebih dari 0", map[string]string{"quantity": "Tidak valid"})
		}
		qty = *req.Quantity
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.repo.CodeExists(ctx, "icd9cm_codes", req.ICD9CMID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, response.Unprocessable("Kode ICD-9-CM tidak ditemukan", map[string]string{"icd9cm_id": "Tidak ditemukan"})
	}
	icd := req.ICD9CMID
	if err := s.repo.CreateProcedure(ctx, &Procedure{RegistrationID: reg.ID, PatientID: reg.PatientID, ICD9CMID: &icd, PerformedBy: &st.EmployeeID,
		PerformedAt: at, Quantity: qty, IsCito: req.IsCito, Findings: clinical.Clean(req.Findings), Notes: clinical.Clean(req.Notes), Status: "SELESAI"}); err != nil {
		return nil, err
	}
	return s.Procedures(ctx, registrationID)
}

func (s *service) CancelProcedure(ctx context.Context, registrationID, id int64) error {
	n, err := s.repo.CancelProcedure(ctx, registrationID, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return response.ErrNotFound
	}
	return nil
}

// ================================================================ Widget spesialistik

var validTeeth = func() map[int16]bool {
	m := map[int16]bool{}
	for q := 1; q <= 4; q++ {
		for t := 1; t <= 8; t++ {
			m[int16(q*10+t)] = true
		}
	}
	for q := 5; q <= 8; q++ {
		for t := 1; t <= 5; t++ {
			m[int16(q*10+t)] = true
		}
	}
	return m
}()

var toothConditions = map[string]bool{"SOUND": true, "CARIES": true, "FILLING": true, "MISSING": true, "CROWN": true, "RCT": true,
	"FRACTURE": true, "RADIX": true, "IMPACTED": true, "BRIDGE": true, "DENTURE": true, "IMPLANT": true, "SEALANT": true, "MOBILITY": true}

func (s *service) Odontogram(ctx context.Context, registrationID int64) ([]OdontogramRow, error) {
	reg, err := clinical.GetRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Odontogram(ctx, reg.PatientID)
	if rows == nil {
		rows = []OdontogramRow{}
	}
	return rows, err
}

func (s *service) SaveOdontogram(ctx context.Context, registrationID int64, req OdontogramRequest, userID int64) ([]OdontogramRow, error) {
	if !validTeeth[req.ToothNumber] {
		return nil, response.Unprocessable("Nomor gigi tidak valid (notasi FDI)", map[string]string{"tooth_number": "11-48 atau 51-85"})
	}
	code := strings.ToUpper(strings.TrimSpace(req.ConditionCode))
	if !toothConditions[code] {
		return nil, response.Unprocessable("Kondisi gigi tidak dikenal", map[string]string{"condition_code": "Tidak dikenal"})
	}
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.repo.WithTx(tx).UpsertOdontogram(ctx, &Odontogram{PatientID: reg.PatientID, RegistrationID: reg.ID, ToothNumber: req.ToothNumber,
			Surface: req.Surface, ConditionCode: code, TreatmentPlanned: clinical.Clean(req.TreatmentPlanned), TreatmentDone: clinical.Clean(req.TreatmentDone),
			Notes: clinical.Clean(req.Notes), RecordedBy: &st.EmployeeID})
	})
	if err != nil {
		return nil, err
	}
	return s.Odontogram(ctx, registrationID)
}

func (s *service) Refraction(ctx context.Context, registrationID int64) (*Refraction, error) {
	x, err := s.repo.Refraction(ctx, registrationID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return x, err
}

func (s *service) SaveRefraction(ctx context.Context, registrationID int64, req RefractionRequest, userID int64) (*Refraction, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	x, err := s.repo.Refraction(ctx, registrationID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if x == nil {
		x = &Refraction{PatientID: reg.PatientID, RegistrationID: reg.ID}
	}
	x.OdSphere, x.OdCylinder, x.OdAxis, x.OdAdd, x.OdVisus, x.OdIop = req.OdSphere, req.OdCylinder, req.OdAxis, req.OdAdd, clinical.Clean(req.OdVisus), req.OdIop
	x.OsSphere, x.OsCylinder, x.OsAxis, x.OsAdd, x.OsVisus, x.OsIop = req.OsSphere, req.OsCylinder, req.OsAxis, req.OsAdd, clinical.Clean(req.OsVisus), req.OsIop
	x.PupillaryDistance, x.ColourVision = req.PupillaryDistance, clinical.Clean(req.ColourVision)
	x.SlitLampFindings, x.FundusFindings, x.ExaminerID = clinical.Clean(req.SlitLampFindings), clinical.Clean(req.FundusFindings), &st.EmployeeID
	if err := s.repo.SaveRefraction(ctx, x); err != nil {
		return nil, err
	}
	return x, nil
}

func (s *service) Growth(ctx context.Context, registrationID int64) ([]GrowthRow, error) {
	reg, err := clinical.GetRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Growth(ctx, reg.PatientID)
	if rows == nil {
		rows = []GrowthRow{}
	}
	return rows, err
}

// nutritionStatus mengklasifikasi status gizi dari z-score BB/TB (Permenkes 2/2020).
func nutritionStatus(z *decimal.Decimal) *string {
	if z == nil {
		return nil
	}
	f, _ := z.Float64()
	var s string
	switch {
	case f < -3:
		s = "Gizi buruk"
	case f < -2:
		s = "Gizi kurang"
	case f <= 1:
		s = "Gizi baik"
	case f <= 2:
		s = "Berisiko gizi lebih"
	case f <= 3:
		s = "Gizi lebih"
	default:
		s = "Obesitas"
	}
	return &s
}

func (s *service) AddGrowth(ctx context.Context, registrationID int64, req GrowthRequest, userID int64) ([]GrowthRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	day := response.Today()
	if req.MeasuredAt != nil && strings.TrimSpace(*req.MeasuredAt) != "" {
		if day, err = response.ParseDate("measured_at", *req.MeasuredAt); err != nil {
			return nil, err
		}
	}
	var birth time.Time
	if err := s.db.WithContext(ctx).Raw("SELECT birth_date FROM patients WHERE id = ?", reg.PatientID).Scan(&birth).Error; err != nil {
		return nil, err
	}
	months := decimal.NewFromFloat(day.Sub(birth).Hours() / 24 / 30.4375).Round(1)
	if months.IsNegative() {
		return nil, response.Unprocessable("Tanggal ukur sebelum tanggal lahir", map[string]string{"measured_at": "Tidak valid"})
	}
	var bmi *decimal.Decimal
	if req.WeightKg != nil && req.LengthHeightCm != nil && req.LengthHeightCm.IsPositive() {
		m := req.LengthHeightCm.Div(decimal.NewFromInt(100))
		v := req.WeightKg.Div(m.Mul(m)).Round(2)
		bmi = &v
	}
	ref := req.ReferenceStandard
	if ref == "" {
		ref = "WHO"
	}
	rid := reg.ID
	if err := s.repo.CreateGrowth(ctx, &Growth{PatientID: reg.PatientID, RegistrationID: &rid, MeasuredAt: day, AgeMonths: months, WeightKg: req.WeightKg,
		LengthHeightCm: req.LengthHeightCm, HeadCircumferenceCm: req.HeadCircumferenceCm, BMI: bmi, ZWeightForAge: req.ZWeightForAge,
		ZHeightForAge: req.ZHeightForAge, ZWeightForHeight: req.ZWeightForHeight, ReferenceStandard: ref, NutritionStatus: nutritionStatus(req.ZWeightForHeight),
		MeasuredBy: &st.EmployeeID}); err != nil {
		return nil, err
	}
	return s.Growth(ctx, registrationID)
}

func (s *service) Partograph(ctx context.Context, registrationID int64) ([]Partograph, error) {
	rows, err := s.repo.Partograph(ctx, registrationID)
	if rows == nil {
		rows = []Partograph{}
	}
	return rows, err
}

func (s *service) AddPartograph(ctx context.Context, registrationID int64, req PartographRequest, userID int64) ([]Partograph, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("observed_at", req.ObservedAt)
	if err != nil {
		return nil, err
	}
	if req.CervicalDilatationCm != nil && (req.CervicalDilatationCm.IsNegative() || req.CervicalDilatationCm.GreaterThan(decimal.NewFromInt(10))) {
		return nil, response.Unprocessable("Pembukaan serviks 0-10 cm", map[string]string{"cervical_dilatation_cm": "0-10"})
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreatePartograph(ctx, &Partograph{RegistrationID: reg.ID, PatientID: reg.PatientID, ObservedAt: at, FetalHeartRate: req.FetalHeartRate,
		AmnioticFluid: req.AmnioticFluid, CervicalDilatationCm: req.CervicalDilatationCm, HeadDescent: req.HeadDescent,
		ContractionsPer10Min: req.ContractionsPer10Min, ContractionDuration: req.ContractionDuration, MaternalPulse: req.MaternalPulse,
		MaternalBpSys: req.MaternalBpSys, MaternalBpDia: req.MaternalBpDia, MaternalTempC: req.MaternalTempC, RecordedBy: &st.EmployeeID}); err != nil {
		return nil, err
	}
	return s.Partograph(ctx, registrationID)
}

// ================================================================ Konsul & surat

func (s *service) Consults(ctx context.Context, registrationID int64, inbox bool, userID int64, status string) ([]ConsultRow, error) {
	var toDoctor, toPoli int64
	if inbox {
		st, err := s.staff(ctx, userID)
		if err != nil {
			return nil, err
		}
		if st.DoctorID == nil {
			return []ConsultRow{}, nil
		}
		toDoctor = *st.DoctorID
		var poli *int64
		_ = s.db.WithContext(ctx).Raw("SELECT main_polyclinic_id FROM doctors WHERE id = ?", toDoctor).Scan(&poli).Error
		if poli != nil {
			toPoli = *poli
		}
	}
	rows, err := s.repo.Consults(ctx, registrationID, toDoctor, toPoli, status)
	if rows == nil {
		rows = []ConsultRow{}
	}
	return rows, err
}

func (s *service) RequestConsult(ctx context.Context, registrationID int64, req ConsultRequest, userID int64) ([]ConsultRow, error) {
	if req.ToPolyclinicID == nil && req.ToDoctorID == nil {
		return nil, response.Unprocessable("Pilih poliklinik atau dokter tujuan konsul", map[string]string{"to_polyclinic_id": "Wajib diisi"})
	}
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(false); err != nil {
		return nil, err
	}
	if req.ToDoctorID != nil {
		if *req.ToDoctorID == *st.DoctorID {
			return nil, response.Unprocessable("Tidak dapat konsul ke diri sendiri", map[string]string{"to_doctor_id": "Pilih dokter lain"})
		}
		ok, err := clinical.CanPractice(ctx, s.db, *req.ToDoctorID, time.Now())
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, response.Unprocessable("STR/SIP dokter tujuan tidak berlaku", map[string]string{"to_doctor_id": "Kredensial tidak berlaku"})
		}
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	urgency := req.Urgency
	if urgency == "" {
		urgency = "ROUTINE"
	}
	if err := s.repo.CreateConsult(ctx, &Consult{RegistrationID: reg.ID, PatientID: reg.PatientID, FromDoctorID: *st.DoctorID, ToPolyclinicID: req.ToPolyclinicID,
		ToDoctorID: req.ToDoctorID, Urgency: urgency, Reason: strings.TrimSpace(req.Reason), Status: "DIAJUKAN", RequestedAt: time.Now()}); err != nil {
		return nil, err
	}
	return s.Consults(ctx, registrationID, false, userID, "")
}

func (s *service) AnswerConsult(ctx context.Context, id int64, req ConsultAnswerRequest, userID int64) error {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return err
	}
	if err := st.RequireDoctor(false); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		c, err := repo.GetConsult(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if c.Status != "DIAJUKAN" && c.Status != "DITERIMA" {
			return response.Conflict("Konsul sudah " + strings.ToLower(c.Status))
		}
		if c.ToDoctorID != nil && *c.ToDoctorID != *st.DoctorID {
			return response.NewError(403, "Konsul ditujukan kepada dokter lain")
		}
		return repo.UpdateConsult(ctx, id, map[string]any{"status": req.Decision, "answer": strings.TrimSpace(req.Answer),
			"answered_at": time.Now(), "to_doctor_id": *st.DoctorID})
	})
}

func (s *service) Letters(ctx context.Context, registrationID int64) ([]LetterRow, error) {
	rows, err := s.repo.Letters(ctx, registrationID)
	if rows == nil {
		rows = []LetterRow{}
	}
	return rows, err
}

func (s *service) CreateLetter(ctx context.Context, registrationID int64, req LetterRequest, userID int64) ([]LetterRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(false); err != nil {
		return nil, err
	}
	planned, err := response.ParseOptionalDate("planned_date", req.PlannedDate)
	if err != nil {
		return nil, err
	}
	if (req.LetterType == "KONTROL" || req.LetterType == "SPRI") && planned == nil {
		return nil, response.Unprocessable("Tanggal rencana wajib diisi", map[string]string{"planned_date": "Wajib diisi"})
	}
	if planned != nil && planned.Before(response.Today()) {
		return nil, response.Unprocessable("Tanggal rencana sudah lewat", map[string]string{"planned_date": "Tidak valid"})
	}
	doctorID := st.DoctorID
	if req.DoctorID != nil {
		doctorID = req.DoctorID
	}
	if doctorID != nil && planned != nil {
		ok, err := clinical.CanPractice(ctx, s.db, *doctorID, *planned)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, response.Unprocessable("STR/SIP dokter tujuan tidak berlaku pada tanggal rencana", map[string]string{"doctor_id": "Kredensial tidak berlaku"})
		}
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, false)
		if err != nil {
			return err
		}
		prefix := map[string]string{"KONTROL": "SKT", "PRB": "PRB", "SPRI": "SPRI", "RUJUKAN_BALIK": "RB"}[req.LetterType]
		no, err := docnumber.Monthly(ctx, tx, "LETTER_"+req.LetterType, prefix, time.Now(), 5)
		if err != nil {
			return err
		}
		poli := req.PolyclinicID
		if poli == nil {
			poli = reg.PolyclinicID
		}
		l := &Letter{LetterType: req.LetterType, LetterNo: no, BPJSLetterNo: clinical.Clean(req.BPJSLetterNo), RegistrationID: reg.ID, PatientID: reg.PatientID,
			DoctorID: doctorID, PolyclinicID: poli, LetterDate: response.Today(), PlannedDate: planned, DiagnosisText: clinical.Clean(req.DiagnosisText),
			Notes: clinical.Clean(req.Notes), Status: "AKTIF"}
		if err := repo.CreateLetter(ctx, l); err != nil {
			return err
		}
		if req.LetterType == "KONTROL" && req.Remind && planned != nil && planned.After(response.Today()) {
			remind := time.Date(planned.Year(), planned.Month(), planned.Day()-1, 8, 0, 0, 0, time.Local)
			if remind.Before(time.Now()) {
				remind = time.Now().Add(time.Hour)
			}
			return repo.CreateReminder(ctx, reg.PatientID, reg.ID, poli, doctorID, *planned, remind)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Letters(ctx, registrationID)
}

// ================================================================ e-Resep

func (s *service) Drugs(ctx context.Context, search string) ([]DrugRow, error) {
	rows, err := s.repo.Drugs(ctx, strings.TrimSpace(search), 30)
	if rows == nil {
		rows = []DrugRow{}
	}
	return rows, err
}

// cdss memeriksa alergi, interaksi, duplikasi, dan obat high-alert.
func (s *service) cdss(ctx context.Context, patientID int64, req RxRequest) ([]CDSSAlert, []DrugRow, error) {
	ids := make([]int64, 0, len(req.Items))
	seen := map[int64]bool{}
	alerts := []CDSSAlert{}
	for _, it := range req.Items {
		if !it.Qty.IsPositive() {
			return nil, nil, response.Unprocessable("Jumlah obat harus lebih dari 0", map[string]string{"items": "Jumlah tidak valid"})
		}
		if seen[it.DrugID] {
			alerts = append(alerts, CDSSAlert{Type: "DUPLIKASI", Severity: "MODERATE", Message: "Obat yang sama diresepkan lebih dari sekali", Blocking: false})
			continue
		}
		seen[it.DrugID] = true
		ids = append(ids, it.DrugID)
	}
	drugs, err := s.repo.DrugsByID(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	if len(drugs) != len(ids) {
		return nil, nil, response.Unprocessable("Ada obat yang tidak ditemukan/nonaktif", map[string]string{"items": "Obat tidak valid"})
	}
	allergies, err := s.repo.DrugAllergies(ctx, patientID)
	if err != nil {
		return nil, nil, err
	}
	// Duplikasi terapi: obat berbeda dengan zat aktif (nama generik) yang sama, mis. Amlodipine 5 mg + 10 mg.
	byGeneric := map[string][]string{}
	for _, d := range drugs {
		if d.GenericName == nil || strings.TrimSpace(*d.GenericName) == "" {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(*d.GenericName))
		byGeneric[k] = append(byGeneric[k], d.Name)
	}
	for _, names := range byGeneric {
		if len(names) > 1 {
			alerts = append(alerts, CDSSAlert{Type: "DUPLIKASI", Severity: "MODERATE", Blocking: false,
				Message: "Duplikasi terapi (zat aktif sama): " + strings.Join(names, " + ")})
		}
	}
	for _, d := range drugs {
		for _, a := range allergies {
			name := strings.ToLower(a.AllergenName)
			match := (a.DrugID != nil && *a.DrugID == d.ID) || strings.Contains(strings.ToLower(d.Name), name) ||
				(d.GenericName != nil && strings.Contains(strings.ToLower(*d.GenericName), name))
			if match {
				alerts = append(alerts, CDSSAlert{Type: "ALERGI", Severity: "KONTRAINDIKASI", Blocking: true,
					Message: fmt.Sprintf("Pasien alergi %s; %s dikontraindikasikan", a.AllergenName, d.Name)})
			}
		}
		if d.IsHighAlert {
			alerts = append(alerts, CDSSAlert{Type: "HIGH_ALERT", Severity: "MODERATE", Message: d.Name + " termasuk obat high-alert: lakukan double check", Blocking: false})
		}
	}
	if len(ids) > 1 {
		inter, err := s.repo.Interactions(ctx, ids)
		if err != nil {
			return nil, nil, err
		}
		for _, x := range inter {
			msg := fmt.Sprintf("Interaksi %s - %s: %s", x.ADrug, x.BDrug, x.Description)
			if x.Management != nil {
				msg += ". Saran: " + *x.Management
			}
			alerts = append(alerts, CDSSAlert{Type: "INTERAKSI", Severity: x.Severity, Message: msg, Blocking: x.Severity == "MAJOR" || x.Severity == "KONTRAINDIKASI"})
		}
	}
	return alerts, drugs, nil
}

func (s *service) CheckRx(ctx context.Context, registrationID int64, req RxRequest) ([]CDSSAlert, error) {
	reg, err := clinical.GetRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	alerts, _, err := s.cdss(ctx, reg.PatientID, req)
	return alerts, err
}

func (s *service) Prescriptions(ctx context.Context, registrationID int64) ([]RxRow, error) {
	rows, err := s.repo.Prescriptions(ctx, registrationID)
	if rows == nil {
		rows = []RxRow{}
	}
	return rows, err
}

func depotFor(rxType string) string {
	switch rxType {
	case "RAWAT_INAP", "PULANG":
		return "RAWAT_INAP"
	case "IGD":
		return "IGD"
	case "KEMOTERAPI":
		return "KEMOTERAPI"
	case "OPERASI":
		return "KAMAR_OPERASI"
	}
	return "RAWAT_JALAN"
}

func (s *service) CreatePrescription(ctx context.Context, registrationID int64, req RxRequest, userID int64) (*RxRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(false); err != nil {
		return nil, err
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	if !st.IsTrainee() {
		ok, err := clinical.CanPractice(ctx, s.db, *st.DoctorID, time.Now())
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, response.NewError(403, "STR/SIP Anda tidak berlaku; tidak dapat menulis resep")
		}
	}
	alerts, _, err := s.cdss(ctx, reg.PatientID, req)
	if err != nil {
		return nil, err
	}
	override := clinical.Clean(req.OverrideReason)
	for _, a := range alerts {
		if a.Blocking && override == nil {
			return nil, &response.AppError{Status: 409, Message: "Resep memiliki peringatan keamanan: " + a.Message + ". Isi alasan override bila tetap diberikan.",
				Fields: map[string]string{"override_reason": "Wajib diisi untuk peringatan berat"}}
		}
	}
	rxType := req.RxType
	if rxType == "" {
		rxType = map[string]string{"IGD": "IGD", "RAWAT_INAP": "RAWAT_INAP"}[reg.VisitType]
		if rxType == "" {
			rxType = "RAWAT_JALAN"
		}
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		no, err := docnumber.Daily(ctx, tx, "RX", "RX", time.Now(), 5)
		if err != nil {
			return err
		}
		depot, err := repo.DepotByType(ctx, depotFor(rxType))
		if err != nil {
			return err
		}
		raw, _ := json.Marshal(alerts)
		rawStr := string(raw)
		status := "DIORDER"
		if st.IsTrainee() {
			status = "DRAFT"
		}
		p := &Prescription{RxNo: no, RegistrationID: reg.ID, PatientID: reg.PatientID, DoctorID: *st.DoctorID, DepotID: depot, RxType: rxType,
			IsCito: req.IsCito, WeightKg: req.WeightKg, CDSSAlerts: &rawStr, CDSSOverrideReason: override, Status: status, PrescribedAt: time.Now(),
			Notes: clinical.Clean(req.Notes)}
		items := make([]PrescriptionItem, len(req.Items))
		for i, it := range req.Items {
			items[i] = PrescriptionItem{DrugID: it.DrugID, Qty: it.Qty, DoseValue: it.DoseValue, DoseUnit: clinical.Clean(it.DoseUnit),
				Frequency: clinical.Clean(it.Frequency), Route: clinical.Clean(it.Route), DurationDays: it.DurationDays,
				Instruction: clinical.Clean(it.Instruction), IsPRN: it.IsPRN, Status: "DIORDER"}
		}
		if err := repo.CreatePrescription(ctx, p, items); err != nil {
			return err
		}
		if st.IsTrainee() {
			sup, err := s.supervisorFor(reg, req.SupervisorID)
			if err != nil {
				return err
			}
			if err := repo.CreateSupervision(ctx, &Supervision{RegistrationID: reg.ID, TraineeID: st.EmployeeID, SupervisorID: sup, Scope: "RESEP",
				Status: "MENUNGGU", PrescriptionID: &p.ID}); err != nil {
				return err
			}
		}
		id = p.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.repo.RxRow(ctx, id)
}

func (s *service) CancelPrescription(ctx context.Context, id, userID int64) error {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		p, err := repo.GetPrescription(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if p.Status != "DRAFT" && p.Status != "DIORDER" {
			return response.Conflict("Resep sudah diproses farmasi (" + p.Status + ")")
		}
		if st.DoctorID == nil || (*st.DoctorID != p.DoctorID && st.IsTrainee()) {
			return response.NewError(403, "Hanya dokter penulis/DPJP yang dapat membatalkan resep")
		}
		if err := repo.UpdatePrescription(ctx, id, map[string]any{"status": "BATAL"}); err != nil {
			return err
		}
		return tx.Model(&Supervision{}).Where("prescription_id = ? AND status IN ('MENUNGGU','REVISI')", id).
			Updates(map[string]any{"status": "DITOLAK", "supervisor_notes": "Resep dibatalkan"}).Error
	})
}

// ================================================================ Resume medis

func (s *service) Resume(ctx context.Context, registrationID int64) (*ResumeRow, error) {
	row, err := s.repo.ResumeRow(ctx, registrationID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = &ResumeRow{RegistrationID: registrationID, Status: "BARU"}
	} else if err != nil {
		return nil, err
	}
	if row.Diagnoses, err = s.Diagnoses(ctx, registrationID); err != nil {
		return nil, err
	}
	if row.Procedures, err = s.Procedures(ctx, registrationID); err != nil {
		return nil, err
	}
	return row, nil
}

func (s *service) SaveResume(ctx context.Context, registrationID int64, req ResumeRequest, userID int64) (*ResumeRow, error) {
	st, err := s.staff(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(req.Finalize); err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, false)
		if err != nil {
			return err
		}
		x, err := repo.GetResume(ctx, registrationID, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if x == nil {
			adm, err := repo.ActiveAdmission(ctx, registrationID)
			if err != nil {
				return err
			}
			x = &Resume{RegistrationID: reg.ID, PatientID: reg.PatientID, AdmissionID: adm, DPJPID: reg.DoctorID, Status: "DRAFT"}
		}
		if x.Status == "FINAL" {
			return response.Conflict("Resume medis sudah final dan ditandatangani")
		}
		x.AnamnesisSummary, x.PhysicalFindings, x.SupportingResults = clinical.Clean(req.AnamnesisSummary), clinical.Clean(req.PhysicalFindings), clinical.Clean(req.SupportingResults)
		x.TherapyGiven, x.HospitalCourse, x.DischargeCondition = clinical.Clean(req.TherapyGiven), clinical.Clean(req.HospitalCourse), clinical.Clean(req.DischargeCondition)
		x.DischargeMedications, x.FollowUpPlan, x.PatientEducation = clinical.Clean(req.DischargeMedications), clinical.Clean(req.FollowUpPlan), clinical.Clean(req.PatientEducation)
		if req.Finalize {
			has, err := repo.HasPrimary(ctx, registrationID, 0)
			if err != nil {
				return err
			}
			if !has {
				return response.Unprocessable("Diagnosis primer wajib diisi sebelum resume difinalkan", map[string]string{"diagnoses": "Belum ada diagnosis primer"})
			}
			if x.HospitalCourse == nil && x.AnamnesisSummary == nil {
				return response.Unprocessable("Ringkasan perjalanan penyakit wajib diisi", map[string]string{"hospital_course": "Wajib diisi"})
			}
			now := time.Now()
			hash, err := clinical.Sign(x, st.EmployeeID, now)
			if err != nil {
				return err
			}
			x.Status, x.SignedAt, x.SignedBy, x.SignatureHash = "FINAL", &now, &st.EmployeeID, &hash
			x.DPJPID = st.DoctorID
		}
		return repo.SaveResume(ctx, x)
	})
	if err != nil {
		return nil, err
	}
	return s.Resume(ctx, registrationID)
}

// ================================================================ Alur pelayanan rawat jalan

func (s *service) StartNurse(ctx context.Context, registrationID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		reg, err := s.openRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		if reg.Status == "TERDAFTAR" || reg.Status == "MENUNGGU_PERAWAT" {
			return s.repo.WithTx(tx).UpdateRegistration(ctx, reg.ID, map[string]any{"status": "DIPERIKSA_PERAWAT"})
		}
		return nil
	})
}

// NurseDone menutup antrean nurse station dan menerbitkan antrean dokter.
func (s *service) NurseDone(ctx context.Context, registrationID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		if reg.VisitType != "RAWAT_JALAN" {
			return response.Conflict("Alur nurse station hanya untuk rawat jalan")
		}
		switch reg.Status {
		case "TERDAFTAR", "MENUNGGU_PERAWAT", "DIPERIKSA_PERAWAT":
		default:
			return response.Conflict("Pasien sudah melewati nurse station (" + reg.Status + ")")
		}
		ok, err := repo.HasVitalToday(ctx, reg.ID)
		if err != nil {
			return err
		}
		if !ok {
			return response.Unprocessable("Tanda vital wajib diisi sebelum pasien diteruskan ke dokter", map[string]string{"vitals": "Belum ada"})
		}
		t, err := repo.OpenTicket(ctx, reg.ID, queue.StageNurseStation)
		if err != nil {
			return err
		}
		in := queue.IssueInput{Stage: queue.StageDoctor, PolyclinicID: reg.PolyclinicID, DoctorID: reg.DoctorID, PatientID: &reg.PatientID, RegistrationID: &reg.ID}
		if t != nil {
			if err := repo.FinishTicket(ctx, t.ID); err != nil {
				return err
			}
			in.ClusterID, in.Priority = t.ClusterID, t.Priority
		}
		if _, err := s.queues.IssueTicket(ctx, tx, in); err != nil {
			return err
		}
		return repo.UpdateRegistration(ctx, reg.ID, map[string]any{"status": "MENUNGGU_DOKTER"})
	})
}

func (s *service) StartExam(ctx context.Context, registrationID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		reg, err := s.openRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		switch reg.Status {
		case "SELESAI", "PULANG", "DIRAWAT":
			return response.Conflict("Kunjungan sudah ditutup (" + reg.Status + ")")
		case "DIPERIKSA_DOKTER":
			return nil
		}
		return s.repo.WithTx(tx).UpdateRegistration(ctx, reg.ID, map[string]any{"status": "DIPERIKSA_DOKTER"})
	})
}

// FinishExam menutup pemeriksaan dokter: wajib diagnosis primer, lalu pasien diteruskan ke farmasi/kasir.
func (s *service) FinishExam(ctx context.Context, registrationID int64, req FinishRequest) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		switch reg.Status {
		case "SELESAI", "PULANG", "DIRAWAT", "FARMASI", "KASIR":
			return response.Conflict("Pemeriksaan sudah diselesaikan (" + reg.Status + ")")
		}
		has, err := repo.HasPrimary(ctx, reg.ID, 0)
		if err != nil {
			return err
		}
		if !has {
			return response.Unprocessable("Diagnosis primer (ICD-10) wajib diisi sebelum menyelesaikan pemeriksaan", map[string]string{"diagnoses": "Belum ada diagnosis primer"})
		}
		var drafts int64
		if err := tx.Model(&CPPT{}).Where("registration_id = ? AND status = 'DRAFT'", reg.ID).Count(&drafts).Error; err != nil {
			return err
		}
		if drafts > 0 {
			return response.Conflict(fmt.Sprintf("Masih ada %d CPPT draf yang belum ditandatangani/diverifikasi DPJP", drafts))
		}
		next := req.Next
		if next == "FARMASI" {
			n, err := repo.CountActiveRx(ctx, reg.ID)
			if err != nil {
				return err
			}
			if n == 0 {
				return response.Unprocessable("Tidak ada e-Resep aktif; pilih Kasir atau Selesai", map[string]string{"next": "Tidak ada resep"})
			}
		}
		t, err := repo.OpenTicket(ctx, reg.ID, queue.StageDoctor)
		if err != nil {
			return err
		}
		var priority int16
		if t != nil {
			priority = t.Priority
			if err := repo.FinishTicket(ctx, t.ID); err != nil {
				return err
			}
		}
		fields := map[string]any{}
		switch next {
		case "FARMASI", "KASIR":
			stage := queue.StagePharmacy
			if next == "KASIR" {
				stage = queue.StageCashier
			}
			if _, err := s.queues.IssueTicket(ctx, tx, queue.IssueInput{Stage: stage, PolyclinicID: reg.PolyclinicID, PatientID: &reg.PatientID,
				RegistrationID: &reg.ID, Priority: priority}); err != nil {
				return err
			}
			fields["status"] = next
		default:
			fields["status"], fields["closed_at"] = "SELESAI", time.Now()
		}
		return repo.UpdateRegistration(ctx, reg.ID, fields)
	})
}

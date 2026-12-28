package emr_clinical

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul emr_clinical.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

func ids(c *gin.Context, names ...string) ([]int64, bool) {
	out := make([]int64, len(names))
	for i, n := range names {
		v, err := response.ParseID(c, n)
		if err != nil {
			response.Fail(c, err)
			return nil, false
		}
		out[i] = v
	}
	return out, true
}

func bind(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		response.Fail(c, err)
		return false
	}
	return true
}

func reply(c *gin.Context, data any, err error, msg string, created bool) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	if created {
		response.Created(c, msg, data)
		return
	}
	response.OK(c, msg, data)
}

// Worklist: GET /emr/worklist?mode=NURSE|DOKTER|RANAP&date=&polyclinic_id=&doctor_id=&ward_id=&search=
func (h *Controller) Worklist(c *gin.Context) {
	date, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if date == nil {
		t := response.Today()
		date = &t
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.Worklist(c.Request.Context(), WorklistQuery{Mode: strings.ToUpper(c.Query("mode")), Date: *date,
		PolyclinicID: response.QueryInt64(c, "polyclinic_id"), DoctorID: response.QueryInt64(c, "doctor_id"), WardID: response.QueryInt64(c, "ward_id"),
		Search: p.Search, Page: p.Page, PerPage: p.PerPage})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// Context: GET /emr/registrations/:id/context
func (h *Controller) Context(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Context(c.Request.Context(), v[0], middleware.UserID(c))
		reply(c, d, err, "OK", false)
	}
}

// Templates: GET /emr/templates
func (h *Controller) Templates(c *gin.Context) {
	d, err := h.svc.Templates(c.Request.Context())
	reply(c, d, err, "OK", false)
}

// ---------------------------------------------------------------- Alergi

func (h *Controller) Allergies(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Allergies(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) AddAllergy(c *gin.Context) {
	v, ok := ids(c, "id")
	var req AllergyRequest
	if ok && bind(c, &req) {
		d, err := h.svc.AddAllergy(c.Request.Context(), v[0], req, middleware.UserID(c))
		if err == nil {
			middleware.SetAudit(c, "patient_allergies", d.ID, nil, d)
		}
		reply(c, d, err, "Alergi dicatat", true)
	}
}

func (h *Controller) DeleteAllergy(c *gin.Context) {
	if v, ok := ids(c, "id", "allergyId"); ok {
		err := h.svc.DeleteAllergy(c.Request.Context(), v[0], v[1])
		middleware.SetAudit(c, "patient_allergies", v[1], nil, nil)
		reply(c, nil, err, "Alergi dihapus", false)
	}
}

// ---------------------------------------------------------------- Vital & asesmen

func (h *Controller) Vitals(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Vitals(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) AddVital(c *gin.Context) {
	v, ok := ids(c, "id")
	var req VitalRequest
	if ok && bind(c, &req) {
		d, err := h.svc.AddVital(c.Request.Context(), v[0], req, middleware.UserID(c))
		if err == nil {
			middleware.SetAudit(c, "vital_signs", d.ID, nil, d)
		}
		reply(c, d, err, "Tanda vital tersimpan", true)
	}
}

func (h *Controller) Assessments(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Assessments(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) SaveAssessment(c *gin.Context) {
	v, ok := ids(c, "id")
	var req AssessmentRequest
	if ok && bind(c, &req) {
		d, err := h.svc.SaveAssessment(c.Request.Context(), v[0], req, middleware.UserID(c))
		if err == nil {
			middleware.SetAudit(c, "assessments", d.ID, nil, d)
		}
		msg := "Draf asesmen tersimpan"
		if req.Finalize {
			msg = "Asesmen difinalkan"
		}
		reply(c, d, err, msg, false)
	}
}

// ---------------------------------------------------------------- CPPT & supervisi

func (h *Controller) CPPTs(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.CPPTs(c.Request.Context(), v[0], strings.ToUpper(c.Query("entry_type")))
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) AddCPPT(c *gin.Context) {
	v, ok := ids(c, "id")
	var req CPPTRequest
	if ok && bind(c, &req) {
		d, err := h.svc.AddCPPT(c.Request.Context(), v[0], req, middleware.UserID(c))
		if err == nil {
			middleware.SetAudit(c, "cppt_entries", d.ID, nil, d)
		}
		msg := "CPPT tersimpan dan ditandatangani"
		if d != nil && d.Status == "DRAFT" {
			msg = "CPPT tersimpan sebagai draf"
		}
		reply(c, d, err, msg, true)
	}
}

func (h *Controller) UpdateCPPT(c *gin.Context) {
	v, ok := ids(c, "cpptId")
	var req CPPTRequest
	if ok && bind(c, &req) {
		d, err := h.svc.UpdateCPPT(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "cppt_entries", v[0], nil, d)
		reply(c, d, err, "Draf CPPT diperbarui", false)
	}
}

func (h *Controller) SignCPPT(c *gin.Context) {
	if v, ok := ids(c, "cpptId"); ok {
		d, err := h.svc.SignCPPT(c.Request.Context(), v[0], middleware.UserID(c))
		middleware.SetAuditAction(c, "SIGN")
		middleware.SetAudit(c, "cppt_entries", v[0], nil, d)
		reply(c, d, err, "CPPT ditandatangani", false)
	}
}

// Supervisions: GET /emr/supervisions?status=&all=true
func (h *Controller) Supervisions(c *gin.Context) {
	p := response.ParsePage(c)
	all := response.QueryBool(c, "all")
	items, total, err := h.svc.Supervisions(c.Request.Context(), middleware.UserID(c), strings.ToUpper(c.Query("status")),
		all != nil && *all && middleware.HasPermission(c, "rme.approve"), p.Page, p.PerPage)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

func (h *Controller) Verify(c *gin.Context) {
	v, ok := ids(c, "supervisionId")
	var req VerifyRequest
	if ok && bind(c, &req) {
		d, err := h.svc.Verify(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAuditAction(c, "VERIFY_"+req.Decision)
		middleware.SetAudit(c, "trainee_supervisions", v[0], nil, d)
		reply(c, d, err, "Keputusan supervisi tersimpan", false)
	}
}

// ---------------------------------------------------------------- Diagnosis & tindakan

func (h *Controller) Diagnoses(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Diagnoses(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) AddDiagnosis(c *gin.Context) {
	v, ok := ids(c, "id")
	var req DiagnosisRequest
	if ok && bind(c, &req) {
		d, err := h.svc.AddDiagnosis(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "diagnoses", v[0], nil, req)
		reply(c, d, err, "Diagnosis ditambahkan", true)
	}
}

func (h *Controller) DeleteDiagnosis(c *gin.Context) {
	if v, ok := ids(c, "id", "itemId"); ok {
		err := h.svc.DeleteDiagnosis(c.Request.Context(), v[0], v[1])
		middleware.SetAudit(c, "diagnoses", v[1], nil, nil)
		reply(c, nil, err, "Diagnosis dihapus", false)
	}
}

func (h *Controller) ICD10(c *gin.Context) {
	d, err := h.svc.ICD10(c.Request.Context(), c.Query("search"))
	reply(c, d, err, "OK", false)
}

func (h *Controller) ICD9(c *gin.Context) {
	d, err := h.svc.ICD9(c.Request.Context(), c.Query("search"))
	reply(c, d, err, "OK", false)
}

func (h *Controller) Procedures(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Procedures(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) AddProcedure(c *gin.Context) {
	v, ok := ids(c, "id")
	var req ProcedureRequest
	if ok && bind(c, &req) {
		d, err := h.svc.AddProcedure(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "medical_procedures", v[0], nil, req)
		reply(c, d, err, "Tindakan dicatat", true)
	}
}

func (h *Controller) CancelProcedure(c *gin.Context) {
	if v, ok := ids(c, "id", "itemId"); ok {
		err := h.svc.CancelProcedure(c.Request.Context(), v[0], v[1])
		middleware.SetAuditAction(c, "CANCEL")
		middleware.SetAudit(c, "medical_procedures", v[1], nil, nil)
		reply(c, nil, err, "Tindakan dibatalkan", false)
	}
}

// ---------------------------------------------------------------- Widget spesialistik

func (h *Controller) Odontogram(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Odontogram(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) SaveOdontogram(c *gin.Context) {
	v, ok := ids(c, "id")
	var req OdontogramRequest
	if ok && bind(c, &req) {
		d, err := h.svc.SaveOdontogram(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "odontogram_records", v[0], nil, req)
		reply(c, d, err, "Odontogram diperbarui", false)
	}
}

func (h *Controller) Refraction(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Refraction(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) SaveRefraction(c *gin.Context) {
	v, ok := ids(c, "id")
	var req RefractionRequest
	if ok && bind(c, &req) {
		d, err := h.svc.SaveRefraction(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "eye_refraction_records", v[0], nil, req)
		reply(c, d, err, "Refraksi tersimpan", false)
	}
}

func (h *Controller) Growth(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Growth(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) AddGrowth(c *gin.Context) {
	v, ok := ids(c, "id")
	var req GrowthRequest
	if ok && bind(c, &req) {
		d, err := h.svc.AddGrowth(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "growth_measurements", v[0], nil, req)
		reply(c, d, err, "Pengukuran tersimpan", true)
	}
}

func (h *Controller) Partograph(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Partograph(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) AddPartograph(c *gin.Context) {
	v, ok := ids(c, "id")
	var req PartographRequest
	if ok && bind(c, &req) {
		d, err := h.svc.AddPartograph(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "partograph_entries", v[0], nil, req)
		reply(c, d, err, "Observasi partograf tersimpan", true)
	}
}

// ---------------------------------------------------------------- Konsul & surat

func (h *Controller) Consults(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Consults(c.Request.Context(), v[0], false, middleware.UserID(c), "")
		reply(c, d, err, "OK", false)
	}
}

// ConsultInbox: GET /emr/consults/inbox?status=
func (h *Controller) ConsultInbox(c *gin.Context) {
	d, err := h.svc.Consults(c.Request.Context(), 0, true, middleware.UserID(c), strings.ToUpper(c.Query("status")))
	reply(c, d, err, "OK", false)
}

func (h *Controller) RequestConsult(c *gin.Context) {
	v, ok := ids(c, "id")
	var req ConsultRequest
	if ok && bind(c, &req) {
		d, err := h.svc.RequestConsult(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "internal_consults", v[0], nil, req)
		reply(c, d, err, "Konsul dikirim", true)
	}
}

func (h *Controller) AnswerConsult(c *gin.Context) {
	v, ok := ids(c, "consultId")
	var req ConsultAnswerRequest
	if ok && bind(c, &req) {
		err := h.svc.AnswerConsult(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAuditAction(c, "ANSWER")
		middleware.SetAudit(c, "internal_consults", v[0], nil, req)
		reply(c, nil, err, "Jawaban konsul tersimpan", false)
	}
}

func (h *Controller) Letters(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Letters(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) CreateLetter(c *gin.Context) {
	v, ok := ids(c, "id")
	var req LetterRequest
	if ok && bind(c, &req) {
		d, err := h.svc.CreateLetter(c.Request.Context(), v[0], req, middleware.UserID(c))
		middleware.SetAudit(c, "control_letters", v[0], nil, req)
		reply(c, d, err, "Surat diterbitkan", true)
	}
}

// ---------------------------------------------------------------- e-Resep

func (h *Controller) Drugs(c *gin.Context) {
	d, err := h.svc.Drugs(c.Request.Context(), c.Query("search"))
	reply(c, d, err, "OK", false)
}

func (h *Controller) CheckRx(c *gin.Context) {
	v, ok := ids(c, "id")
	var req RxRequest
	if ok && bind(c, &req) {
		d, err := h.svc.CheckRx(c.Request.Context(), v[0], req)
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) Prescriptions(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Prescriptions(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) CreatePrescription(c *gin.Context) {
	v, ok := ids(c, "id")
	var req RxRequest
	if ok && bind(c, &req) {
		d, err := h.svc.CreatePrescription(c.Request.Context(), v[0], req, middleware.UserID(c))
		if err == nil {
			middleware.SetAudit(c, "prescriptions", d.ID, nil, d)
		}
		msg := "e-Resep dikirim ke farmasi"
		if d != nil && d.Status == "DRAFT" {
			msg = "e-Resep tersimpan sebagai draf, menunggu verifikasi DPJP"
		}
		reply(c, d, err, msg, true)
	}
}

func (h *Controller) CancelPrescription(c *gin.Context) {
	if v, ok := ids(c, "rxId"); ok {
		err := h.svc.CancelPrescription(c.Request.Context(), v[0], middleware.UserID(c))
		middleware.SetAuditAction(c, "CANCEL")
		middleware.SetAudit(c, "prescriptions", v[0], nil, nil)
		reply(c, nil, err, "Resep dibatalkan", false)
	}
}

// ---------------------------------------------------------------- Resume & alur

func (h *Controller) Resume(c *gin.Context) {
	if v, ok := ids(c, "id"); ok {
		d, err := h.svc.Resume(c.Request.Context(), v[0])
		reply(c, d, err, "OK", false)
	}
}

func (h *Controller) SaveResume(c *gin.Context) {
	v, ok := ids(c, "id")
	var req ResumeRequest
	if ok && bind(c, &req) {
		d, err := h.svc.SaveResume(c.Request.Context(), v[0], req, middleware.UserID(c))
		if req.Finalize {
			middleware.SetAuditAction(c, "SIGN")
		}
		middleware.SetAudit(c, "medical_resumes", v[0], nil, d)
		reply(c, d, err, map[bool]string{true: "Resume medis difinalkan & ditandatangani", false: "Draf resume tersimpan"}[req.Finalize], false)
	}
}

func (h *Controller) flow(c *gin.Context, action string) {
	v, ok := ids(c, "id")
	if !ok {
		return
	}
	var (
		err error
		msg string
	)
	switch action {
	case "START_NURSE":
		err, msg = h.svc.StartNurse(c.Request.Context(), v[0]), "Skrining perawat dimulai"
	case "NURSE_DONE":
		err, msg = h.svc.NurseDone(c.Request.Context(), v[0]), "Pasien diteruskan ke antrean dokter"
	case "START_EXAM":
		err, msg = h.svc.StartExam(c.Request.Context(), v[0]), "Pemeriksaan dokter dimulai"
	default:
		var req FinishRequest
		if !bind(c, &req) {
			return
		}
		err, msg = h.svc.FinishExam(c.Request.Context(), v[0], req), "Pemeriksaan selesai"
	}
	middleware.SetAuditAction(c, action)
	middleware.SetAudit(c, "registrations", v[0], nil, gin.H{"action": action})
	reply(c, nil, err, msg, false)
}

func (h *Controller) StartNurse(c *gin.Context) { h.flow(c, "START_NURSE") }
func (h *Controller) NurseDone(c *gin.Context)  { h.flow(c, "NURSE_DONE") }
func (h *Controller) StartExam(c *gin.Context)  { h.flow(c, "START_EXAM") }
func (h *Controller) FinishExam(c *gin.Context) { h.flow(c, "FINISH_EXAM") }

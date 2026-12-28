package patient

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul patient.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// fail menulis error; DuplicateError dikirim sebagai 409 beserta daftar kandidat agar UI dapat menampilkannya.
func fail(c *gin.Context, err error) {
	var dup *DuplicateError
	if errors.As(err, &dup) {
		c.AbortWithStatusJSON(statusDuplicate, response.Body{Success: false, Message: dup.Error(), Data: dup.Result})
		return
	}
	response.Fail(c, err)
}

// List: GET /patients?search=&birth_date=&gender=&status=&page=&per_page=&sort_by=&sort_dir=
func (h *Controller) List(c *gin.Context) {
	p := response.ParsePage(c)
	birth, err := response.QueryDate(c, "birth_date")
	if err != nil {
		fail(c, err)
		return
	}
	items, total, err := h.svc.List(c.Request.Context(), ListQuery{
		Search: p.Search, BirthDate: birth, Gender: c.Query("gender"), Status: strings.ToUpper(c.Query("status")),
		Page: p.Page, PerPage: p.PerPage, SortBy: p.SortBy, SortDir: p.SortDir,
	})
	if err != nil {
		fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// Get: GET /patients/:id
func (h *Controller) Get(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	p, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, "OK", p)
}

// Create: POST /patients
func (h *Controller) Create(c *gin.Context) {
	var req PatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	p, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patients", p.ID, nil, p)
	response.Created(c, "Pasien terdaftar dengan No. RM "+p.MedicalRecordNo, p)
}

// Update: PUT /patients/:id
func (h *Controller) Update(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	var req PatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	old, _ := h.svc.Get(c.Request.Context(), id)
	p, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patients", id, old, p)
	response.OK(c, "Data pasien diperbarui", p)
}

// SetStatus: PATCH /patients/:id/status
func (h *Controller) SetStatus(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	var req StatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	p, err := h.svc.SetStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "STATUS_"+req.Status)
	middleware.SetAudit(c, "patients", id, nil, gin.H{"status": req.Status})
	response.OK(c, "Status pasien diperbarui", p)
}

// MarkDeceased: POST /patients/:id/deceased
func (h *Controller) MarkDeceased(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	var req DeceasedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	p, err := h.svc.MarkDeceased(c.Request.Context(), id, req)
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "MARK_DECEASED")
	middleware.SetAudit(c, "patients", id, nil, gin.H{"deceased_at": p.DeceasedAt})
	response.OK(c, "Pasien ditandai meninggal", p)
}

// Delete: DELETE /patients/:id
func (h *Controller) Delete(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	old, _ := h.svc.Get(c.Request.Context(), id)
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patients", id, old, nil)
	response.OK(c, "Pasien dihapus", nil)
}

// ---------------------------------------------------------------- Duplikasi

// CheckDuplicates: POST /patients/check-duplicates
func (h *Controller) CheckDuplicates(c *gin.Context) {
	var req DuplicateCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.CheckDuplicates(c.Request.Context(), req)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, "OK", res)
}

// ScanDuplicates: POST /patients/duplicates/scan
func (h *Controller) ScanDuplicates(c *gin.Context) {
	res, err := h.svc.ScanDuplicates(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "SCAN_DUPLICATES")
	middleware.SetAudit(c, "patient_duplicate_candidates", nil, nil, res)
	response.OK(c, "Pemindaian duplikat selesai", res)
}

// ListCandidates: GET /patients/duplicates?status=&patient_id=
func (h *Controller) ListCandidates(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListCandidates(c.Request.Context(), strings.ToUpper(c.Query("status")), response.QueryInt64(c, "patient_id"), p.Page, p.PerPage)
	if err != nil {
		fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// UpdateCandidate: PATCH /patients/duplicates/:id
func (h *Controller) UpdateCandidate(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	var req CandidateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.UpdateCandidateStatus(c.Request.Context(), id, req.Status, middleware.UserID(c))
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patient_duplicate_candidates", id, nil, gin.H{"status": req.Status})
	response.OK(c, "Status kandidat diperbarui", res)
}

// Merge: POST /patients/merge
func (h *Controller) Merge(c *gin.Context) {
	var req MergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.Merge(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "MERGE")
	middleware.SetAudit(c, "patient_merge_logs", res.ID, nil, res)
	response.Created(c, "No. RM berhasil di-merge", res)
}

// ListMergeLogs: GET /patients/merge-logs?patient_id=
func (h *Controller) ListMergeLogs(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListMergeLogs(c.Request.Context(), response.QueryInt64(c, "patient_id"), p.Page, p.PerPage)
	if err != nil {
		fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// Unmerge: POST /patients/merge-logs/:id/revert
func (h *Controller) Unmerge(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.Unmerge(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "UNMERGE")
	middleware.SetAudit(c, "patient_merge_logs", id, nil, res)
	response.OK(c, "Merge dibatalkan", res)
}

// ---------------------------------------------------------------- Penjamin

// ListInsurances: GET /patients/:id/insurances
func (h *Controller) ListInsurances(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	items, err := h.svc.ListInsurances(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// CreateInsurance: POST /patients/:id/insurances
func (h *Controller) CreateInsurance(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	var req InsuranceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.CreateInsurance(c.Request.Context(), id, req)
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patient_insurances", res.ID, nil, res)
	response.Created(c, "Penjamin ditambahkan", res)
}

// UpdateInsurance: PUT /patients/:id/insurances/:insuranceId
func (h *Controller) UpdateInsurance(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	insID, err := response.ParseID(c, "insuranceId")
	if err != nil {
		fail(c, err)
		return
	}
	var req InsuranceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.UpdateInsurance(c.Request.Context(), id, insID, req)
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patient_insurances", insID, nil, res)
	response.OK(c, "Penjamin diperbarui", res)
}

// DeleteInsurance: DELETE /patients/:id/insurances/:insuranceId
func (h *Controller) DeleteInsurance(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	insID, err := response.ParseID(c, "insuranceId")
	if err != nil {
		fail(c, err)
		return
	}
	if err := h.svc.DeleteInsurance(c.Request.Context(), id, insID); err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patient_insurances", insID, nil, nil)
	response.OK(c, "Penjamin dihapus", nil)
}

// ListPayers: GET /payers?payer_type=
func (h *Controller) ListPayers(c *gin.Context) {
	items, err := h.svc.ListPayers(c.Request.Context(), strings.ToUpper(c.Query("payer_type")))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// ---------------------------------------------------------------- OCR

// ParseOCR: POST /patients/ocr/parse
func (h *Controller) ParseOCR(c *gin.Context) {
	var req OCRParseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, "OK", h.svc.ParseOCR(req))
}

// ListOCR: GET /patients/:id/ocr-documents
func (h *Controller) ListOCR(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	items, err := h.svc.ListOCR(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// SaveOCR: POST /patients/:id/ocr-documents
func (h *Controller) SaveOCR(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	var req OCRSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.SaveOCR(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAudit(c, "patient_ocr_documents", res.ID, nil, res)
	response.Created(c, "Dokumen OCR disimpan", res)
}

// ---------------------------------------------------------------- Gelang & riwayat

// PrintWristband: POST /patients/:id/wristbands
func (h *Controller) PrintWristband(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	var req WristbandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := h.svc.PrintWristband(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "PRINT_WRISTBAND")
	middleware.SetAudit(c, "patient_wristbands", res.ID, nil, res)
	response.Created(c, "Data gelang siap dicetak", res)
}

// Visits: GET /patients/:id/visits
func (h *Controller) Visits(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		fail(c, err)
		return
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.Visits(c.Request.Context(), id, p.Page, p.PerPage)
	if err != nil {
		fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

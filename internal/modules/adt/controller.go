package adt

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul adt.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// BedMap: GET /adt/bed-map?ward_id=&ward_class=&status=
func (h *Controller) BedMap(c *gin.Context) {
	m, err := h.svc.BedMap(c.Request.Context(), BedMapQuery{WardID: response.QueryInt64(c, "ward_id"),
		WardClass: strings.ToUpper(c.Query("ward_class")), Status: strings.ToUpper(c.Query("status"))})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", m)
}

// Wards: GET /adt/wards
func (h *Controller) Wards(c *gin.Context) {
	items, err := h.svc.Wards(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// SetBedStatus: PATCH /adt/beds/:id/status
func (h *Controller) SetBedStatus(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req BedStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	b, err := h.svc.SetBedStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "BED_"+req.Status)
	middleware.SetAudit(c, "beds", id, nil, b)
	response.OK(c, "Status bed "+b.BedCode+" menjadi "+b.Status, b)
}

// ListReservations: GET /adt/reservations?status=
func (h *Controller) ListReservations(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListReservations(c.Request.Context(), strings.ToUpper(c.Query("status")), p.Page, p.PerPage)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// Reserve: POST /adt/reservations
func (h *Controller) Reserve(c *gin.Context) {
	var req ReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.Reserve(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "bed_reservations", r.ID, nil, r)
	response.Created(c, "Bed direservasi", r)
}

// CancelReservation: POST /adt/reservations/:id/cancel
func (h *Controller) CancelReservation(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.CancelReservation(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CANCEL")
	middleware.SetAudit(c, "bed_reservations", id, nil, gin.H{"status": "DIBATALKAN"})
	response.OK(c, "Reservasi dibatalkan", nil)
}

// ListAdmissions: GET /adt/admissions?status=AKTIF|DIRAWAT|...&ward_id=&search=
func (h *Controller) ListAdmissions(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListAdmissions(c.Request.Context(), AdmissionQuery{Status: strings.ToUpper(c.Query("status")),
		WardID: response.QueryInt64(c, "ward_id"), Search: p.Search, Page: p.Page, PerPage: p.PerPage})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GetAdmission: GET /adt/admissions/:id
func (h *Controller) GetAdmission(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.GetAdmission(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", a)
}

// Admit: POST /adt/admissions
func (h *Controller) Admit(c *gin.Context) {
	var req AdmitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.Admit(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "ADMIT")
	middleware.SetAudit(c, "admissions", a.ID, nil, a)
	response.Created(c, "Pasien diterima rawat inap: "+a.AdmissionNo, a)
}

// Transfer: POST /adt/admissions/:id/transfer
func (h *Controller) Transfer(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.Transfer(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "TRANSFER")
	middleware.SetAudit(c, "admissions", id, nil, gin.H{"bed_id": req.BedID, "reason": req.Reason})
	response.OK(c, "Pasien dipindahkan", a)
}

// SaveDischargePlan: PUT /adt/admissions/:id/discharge-plan
func (h *Controller) SaveDischargePlan(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req DischargePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.SaveDischargePlan(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "discharge_plans", p.ID, nil, p)
	response.OK(c, "Rencana pulang disimpan", p)
}

// Discharge: POST /adt/admissions/:id/discharge
func (h *Controller) Discharge(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req DischargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.Discharge(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "DISCHARGE")
	middleware.SetAudit(c, "admissions", id, nil, a)
	response.OK(c, "Pasien dipulangkan", a)
}

// CancelAdmission: POST /adt/admissions/:id/cancel
func (h *Controller) CancelAdmission(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req CancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.CancelAdmission(c.Request.Context(), id, req.Reason)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CANCEL")
	middleware.SetAudit(c, "admissions", id, nil, gin.H{"reason": req.Reason})
	response.OK(c, "Admisi dibatalkan", a)
}

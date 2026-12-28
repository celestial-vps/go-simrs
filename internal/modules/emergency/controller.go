package emergency

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul emergency.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// Board: GET /igd/board?active=true&search=
func (h *Controller) Board(c *gin.Context) {
	active := response.QueryBool(c, "active")
	b, err := h.svc.Board(c.Request.Context(), active == nil || *active, c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", b)
}

// Triage: PUT /igd/registrations/:id/triage
func (h *Controller) Triage(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req TriageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	it, err := h.svc.Triage(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "TRIAGE")
	middleware.SetAudit(c, "triage_records", it.TriageID, nil, it)
	response.OK(c, "Triase tersimpan: "+*it.Color, it)
}

// SeenByDoctor: POST /igd/registrations/:id/seen
func (h *Controller) SeenByDoctor(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	it, err := h.svc.SeenByDoctor(c.Request.Context(), id, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "SEEN_BY_DOCTOR")
	middleware.SetAudit(c, "triage_records", it.TriageID, nil, it)
	response.OK(c, "Waktu tanggap dokter tercatat", it)
}

// Activations: GET /igd/activations?active=true
func (h *Controller) Activations(c *gin.Context) {
	active := response.QueryBool(c, "active")
	rows, err := h.svc.Activations(c.Request.Context(), active != nil && *active)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Activate: POST /igd/activations
func (h *Controller) Activate(c *gin.Context) {
	var req ActivationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.Activate(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "ACTIVATE_"+req.CodeType)
	middleware.SetAudit(c, "emergency_activations", a.ID, nil, a)
	response.Created(c, req.CodeType+" diaktifkan di "+a.Location, a)
}

// UpdateActivation: POST /igd/activations/:id
func (h *Controller) UpdateActivation(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ActivationUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.UpdateActivation(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, req.Action)
	middleware.SetAudit(c, "emergency_activations", id, nil, a)
	response.OK(c, "Aktivasi diperbarui", a)
}

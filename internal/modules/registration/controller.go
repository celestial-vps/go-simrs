package registration

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul registration.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// List: GET /registrations?date_from=&date_to=&visit_type=&polyclinic_id=&doctor_id=&patient_id=&payer_id=&status=&active=&search=
func (h *Controller) List(c *gin.Context) {
	from, err := response.QueryDate(c, "date_from")
	if err != nil {
		response.Fail(c, err)
		return
	}
	to, err := response.QueryDate(c, "date_to")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if from == nil {
		t := response.Today()
		from = &t
	}
	if to == nil {
		to = from
	}
	active := response.QueryBool(c, "active")
	p := response.ParsePage(c)
	items, total, err := h.svc.List(c.Request.Context(), ListQuery{
		DateFrom: *from, DateTo: *to, VisitType: strings.ToUpper(c.Query("visit_type")),
		PolyclinicID: response.QueryInt64(c, "polyclinic_id"), DoctorID: response.QueryInt64(c, "doctor_id"),
		PatientID: response.QueryInt64(c, "patient_id"), PayerID: response.QueryInt64(c, "payer_id"),
		Status: strings.ToUpper(c.Query("status")), ActiveOnly: active != nil && *active,
		Search: p.Search, Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// Get: GET /registrations/:id
func (h *Controller) Get(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// Create: POST /registrations
func (h *Controller) Create(c *gin.Context) {
	var req RegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	res, err := h.svc.Create(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "registrations", res.Registration.ID, nil, res)
	msg := "Registrasi berhasil: " + res.Registration.RegistrationNo
	if res.Ticket != nil {
		msg += ", antrean " + res.Ticket.TicketNo
	}
	response.Created(c, msg, res)
}

// Update: PATCH /registrations/:id
func (h *Controller) Update(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.Get(c.Request.Context(), id)
	r, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "registrations", id, old, r)
	response.OK(c, "Data kunjungan diperbarui", r)
}

// Cancel: POST /registrations/:id/cancel
func (h *Controller) Cancel(c *gin.Context) {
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
	r, err := h.svc.Cancel(c.Request.Context(), id, req.Reason)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CANCEL")
	middleware.SetAudit(c, "registrations", id, nil, gin.H{"reason": req.Reason, "registration": r})
	response.OK(c, "Registrasi dibatalkan", r)
}

package radiology

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul radiology.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) respond(c *gin.Context, d *OrderDetail, err error, msg string) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "rad_orders", d.ID, nil, d)
	response.OK(c, msg, d)
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return 0, false
	}
	return id, true
}

// Exams: GET /rad/exams?search=&modality=
func (h *Controller) Exams(c *gin.Context) {
	rows, err := h.svc.Exams(c.Request.Context(), c.Query("search"), c.Query("modality"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Orders: GET /rad/orders?registration_id=&status=&modality=&date=&search=&active=
func (h *Controller) Orders(c *gin.Context) {
	d, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	active := response.QueryBool(c, "active")
	q := OrderQuery{RegistrationID: response.QueryInt64(c, "registration_id"), Status: c.Query("status"), Modality: c.Query("modality"),
		Date: d, Search: c.Query("search"), Active: active != nil && *active}
	rows, err := h.svc.Orders(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Create: POST /rad/orders
func (h *Controller) Create(c *gin.Context) {
	var req OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	rows, err := h.svc.CreateOrders(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	if len(rows) > 0 {
		middleware.SetAudit(c, "rad_orders", rows[0].ID, nil, rows)
	}
	response.Created(c, "Order radiologi dibuat", rows)
}

// Detail: GET /rad/orders/:id
func (h *Controller) Detail(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	d, err := h.svc.Detail(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", d)
}

// Schedule: POST /rad/orders/:id/schedule
func (h *Controller) Schedule(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req ScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "SCHEDULE")
	d, err := h.svc.Schedule(c.Request.Context(), id, req)
	h.respond(c, d, err, "Pemeriksaan dijadwalkan & dikirim ke modality worklist")
}

// Start: POST /rad/orders/:id/start
func (h *Controller) Start(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "START")
	d, err := h.svc.Start(c.Request.Context(), id)
	h.respond(c, d, err, "Pemeriksaan dimulai")
}

// Perform: POST /rad/orders/:id/perform
func (h *Controller) Perform(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req PerformRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "PERFORM")
	d, err := h.svc.Perform(c.Request.Context(), id, req, middleware.UserID(c))
	h.respond(c, d, err, "Studi tersimpan; menunggu ekspertise")
}

// SaveReport: PUT /rad/orders/:id/report
func (h *Controller) SaveReport(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	d, err := h.svc.SaveReport(c.Request.Context(), id, req, middleware.UserID(c))
	h.respond(c, d, err, "Draf ekspertise tersimpan")
}

// SignReport: POST /rad/orders/:id/report/sign
func (h *Controller) SignReport(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "SIGN")
	d, err := h.svc.SignReport(c.Request.Context(), id, middleware.UserID(c))
	h.respond(c, d, err, "Ekspertise ditandatangani (FINAL)")
}

// Addendum: POST /rad/orders/:id/report/addendum
func (h *Controller) Addendum(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req AddendumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "ADDENDUM")
	d, err := h.svc.Addendum(c.Request.Context(), id, req, middleware.UserID(c))
	h.respond(c, d, err, "Addendum ditambahkan")
}

// Cancel: POST /rad/orders/:id/cancel
func (h *Controller) Cancel(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req CancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CANCEL")
	d, err := h.svc.Cancel(c.Request.Context(), id, req.Reason)
	h.respond(c, d, err, "Order radiologi dibatalkan")
}

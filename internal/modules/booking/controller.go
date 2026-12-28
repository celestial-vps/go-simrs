package booking

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul booking.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// List: GET /bookings?date_from=&date_to=&polyclinic_id=&doctor_id=&patient_id=&status=&channel=&search=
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
	p := response.ParsePage(c)
	items, total, err := h.svc.List(c.Request.Context(), ListQuery{
		DateFrom: *from, DateTo: *to, PolyclinicID: response.QueryInt64(c, "polyclinic_id"), DoctorID: response.QueryInt64(c, "doctor_id"),
		PatientID: response.QueryInt64(c, "patient_id"), Status: strings.ToUpper(c.Query("status")), Channel: strings.ToUpper(c.Query("channel")),
		Search: p.Search, Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// Get: GET /bookings/:id
func (h *Controller) Get(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	b, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", b)
}

// GetByCode: GET /bookings/by-code/:code
func (h *Controller) GetByCode(c *gin.Context) {
	b, err := h.svc.GetByCode(c.Request.Context(), c.Param("code"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", b)
}

// Create: POST /bookings
func (h *Controller) Create(c *gin.Context) {
	var req BookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	b, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "bookings", b.ID, nil, b)
	response.Created(c, "Booking berhasil: "+b.BookingCode, b)
}

// CheckIn: POST /bookings/:id/check-in
func (h *Controller) CheckIn(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req CheckInRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, err)
			return
		}
	}
	res, err := h.svc.CheckIn(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CHECK_IN")
	middleware.SetAudit(c, "bookings", id, nil, res)
	msg := "Check-in berhasil"
	if res.Ticket != nil {
		msg += ", nomor antrean pendaftaran " + res.Ticket.TicketNo
	}
	response.OK(c, msg, res)
}

// Cancel: POST /bookings/:id/cancel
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
	b, err := h.svc.Cancel(c.Request.Context(), id, req.Reason)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CANCEL")
	middleware.SetAudit(c, "bookings", id, nil, b)
	response.OK(c, "Booking dibatalkan", b)
}

// MarkNoShow: POST /bookings/no-show
func (h *Controller) MarkNoShow(c *gin.Context) {
	res, err := h.svc.MarkNoShow(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "NO_SHOW")
	middleware.SetAudit(c, "bookings", nil, nil, res)
	response.OK(c, "Booking lewat tanggal ditandai tidak hadir", res)
}

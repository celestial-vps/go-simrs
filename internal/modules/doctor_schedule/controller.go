package doctor_schedule

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul doctor_schedule.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// ListSchedules: GET /doctor-schedules?polyclinic_id=&doctor_id=&day_of_week=&active=&search=
func (h *Controller) ListSchedules(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListSchedules(c.Request.Context(), ScheduleQuery{
		PolyclinicID: response.QueryInt64(c, "polyclinic_id"), DoctorID: response.QueryInt64(c, "doctor_id"),
		DayOfWeek: response.QueryInt(c, "day_of_week", 0), Active: response.QueryBool(c, "active"),
		Search: p.Search, Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GetSchedule: GET /doctor-schedules/:id
func (h *Controller) GetSchedule(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	s, err := h.svc.GetSchedule(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", s)
}

// CreateSchedule: POST /doctor-schedules
func (h *Controller) CreateSchedule(c *gin.Context) {
	var req ScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	s, err := h.svc.CreateSchedule(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_schedules", s.ID, nil, s)
	response.Created(c, "Jadwal praktik ditambahkan", s)
}

// UpdateSchedule: PUT /doctor-schedules/:id
func (h *Controller) UpdateSchedule(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetSchedule(c.Request.Context(), id)
	s, err := h.svc.UpdateSchedule(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_schedules", id, old, s)
	response.OK(c, "Jadwal praktik diperbarui", s)
}

// DeleteSchedule: DELETE /doctor-schedules/:id
func (h *Controller) DeleteSchedule(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetSchedule(c.Request.Context(), id)
	if err := h.svc.DeleteSchedule(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_schedules", id, old, nil)
	response.OK(c, "Jadwal praktik dihapus", nil)
}

// ListExceptions: GET /doctor-schedule-exceptions?date_from=&date_to=&doctor_id=
func (h *Controller) ListExceptions(c *gin.Context) {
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
		t := from.AddDate(0, 1, 0)
		to = &t
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.ListExceptions(c.Request.Context(), *from, *to, response.QueryInt64(c, "doctor_id"), p.Page, p.PerPage)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// CreateException: POST /doctor-schedule-exceptions
func (h *Controller) CreateException(c *gin.Context) {
	var req ExceptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	e, err := h.svc.CreateException(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_schedule_exceptions", e.ID, nil, e)
	msg := "Pengecualian jadwal dicatat"
	if e.ActiveBookings > 0 {
		msg += "; terdapat booking aktif yang perlu dihubungi/dipindahkan"
	}
	response.Created(c, msg, e)
}

// DeleteException: DELETE /doctor-schedule-exceptions/:id
func (h *Controller) DeleteException(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteException(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_schedule_exceptions", id, nil, nil)
	response.OK(c, "Pengecualian jadwal dihapus", nil)
}

// Availability: GET /doctor-schedules/availability?date=&polyclinic_id=&doctor_id=&payer_type=
func (h *Controller) Availability(c *gin.Context) {
	date, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if date == nil {
		t := response.Today()
		date = &t
	}
	items, err := h.svc.Availability(c.Request.Context(), AvailabilityQuery{
		Date: *date, PolyclinicID: response.QueryInt64(c, "polyclinic_id"), DoctorID: response.QueryInt64(c, "doctor_id"),
		PayerType: strings.ToUpper(c.Query("payer_type")),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// LookupDoctors: GET /front-office/doctors?search=&polyclinic_id=
func (h *Controller) LookupDoctors(c *gin.Context) {
	items, err := h.svc.LookupDoctors(c.Request.Context(), c.Query("search"), response.QueryInt64(c, "polyclinic_id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// LookupPolyclinics: GET /front-office/polyclinics?search=
func (h *Controller) LookupPolyclinics(c *gin.Context) {
	items, err := h.svc.LookupPolyclinics(c.Request.Context(), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

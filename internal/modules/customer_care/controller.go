package customer_care

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul customer_care.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// period membaca date_from/date_to; default awal bulan berjalan s.d. hari ini.
func period(c *gin.Context) (time.Time, time.Time, error) {
	from, err := response.QueryDate(c, "date_from")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	to, err := response.QueryDate(c, "date_to")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	today := response.Today()
	if from == nil {
		f := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)
		from = &f
	}
	if to == nil {
		to = &today
	}
	if to.Before(*from) {
		return time.Time{}, time.Time{}, response.BadRequest("date_to harus setelah date_from")
	}
	return *from, *to, nil
}

// ---------------------------------------------------------------- Pengaduan

// ListComplaints: GET /customer-care/complaints?status=&severity=&category=&unit_id=&overdue=&date_from=&date_to=&search=
func (h *Controller) ListComplaints(c *gin.Context) {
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
	overdue := response.QueryBool(c, "overdue")
	p := response.ParsePage(c)
	items, total, err := h.svc.ListComplaints(c.Request.Context(), ComplaintQuery{
		Status: strings.ToUpper(c.Query("status")), Severity: strings.ToUpper(c.Query("severity")), Category: strings.ToUpper(c.Query("category")),
		UnitID: response.QueryInt64(c, "unit_id"), Overdue: overdue != nil && *overdue, DateFrom: from, DateTo: to,
		Search: p.Search, Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GetComplaint: GET /customer-care/complaints/:id
func (h *Controller) GetComplaint(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.GetComplaint(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// CreateComplaint: POST /customer-care/complaints
func (h *Controller) CreateComplaint(c *gin.Context) {
	var req ComplaintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.CreateComplaint(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "complaint_tickets", r.ID, nil, r)
	response.Created(c, "Pengaduan dicatat: "+r.TicketNo, r)
}

// UpdateComplaint: PUT /customer-care/complaints/:id
func (h *Controller) UpdateComplaint(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ComplaintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetComplaint(c.Request.Context(), id)
	r, err := h.svc.UpdateComplaint(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "complaint_tickets", id, old, r)
	response.OK(c, "Pengaduan diperbarui", r)
}

// AssignComplaint: POST /customer-care/complaints/:id/assign
func (h *Controller) AssignComplaint(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req AssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.AssignComplaint(c.Request.Context(), id, req.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "ASSIGN")
	middleware.SetAudit(c, "complaint_tickets", id, nil, gin.H{"assigned_to": req.UserID})
	response.OK(c, "Pengaduan ditugaskan", r)
}

// ResolveComplaint: POST /customer-care/complaints/:id/resolve
func (h *Controller) ResolveComplaint(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ResolveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.ResolveComplaint(c.Request.Context(), id, req.Resolution)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "RESOLVE")
	middleware.SetAudit(c, "complaint_tickets", id, nil, r)
	response.OK(c, "Pengaduan diselesaikan", r)
}

func (h *Controller) simple(c *gin.Context, action string) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var (
		r   *ComplaintResponse
		msg string
	)
	if action == "CLOSE" {
		r, err = h.svc.CloseComplaint(c.Request.Context(), id)
		msg = "Pengaduan ditutup"
	} else {
		r, err = h.svc.EscalateComplaint(c.Request.Context(), id)
		msg = "Pengaduan dieskalasi"
	}
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, action)
	middleware.SetAudit(c, "complaint_tickets", id, nil, gin.H{"status": r.Status})
	response.OK(c, msg, r)
}

// CloseComplaint: POST /customer-care/complaints/:id/close
func (h *Controller) CloseComplaint(c *gin.Context) { h.simple(c, "CLOSE") }

// EscalateComplaint: POST /customer-care/complaints/:id/escalate
func (h *Controller) EscalateComplaint(c *gin.Context) { h.simple(c, "ESCALATE") }

// DeleteComplaint: DELETE /customer-care/complaints/:id
func (h *Controller) DeleteComplaint(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteComplaint(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "complaint_tickets", id, nil, nil)
	response.OK(c, "Pengaduan dihapus", nil)
}

// ComplaintSummary: GET /customer-care/complaints/summary?date_from=&date_to=
func (h *Controller) ComplaintSummary(c *gin.Context) {
	from, to, err := period(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.ComplaintSummary(c.Request.Context(), from, to)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// ---------------------------------------------------------------- IKM

// IKMElements: GET /customer-care/ikm/elements
func (h *Controller) IKMElements(c *gin.Context) { response.OK(c, "OK", IKMElements) }

// ListSurveys: GET /customer-care/ikm?date_from=&date_to=&unit_id=
func (h *Controller) ListSurveys(c *gin.Context) {
	from, to, err := period(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.ListSurveys(c.Request.Context(), from, to, response.QueryInt64(c, "unit_id"), p.Page, p.PerPage)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// CreateSurvey: POST /customer-care/ikm
func (h *Controller) CreateSurvey(c *gin.Context) {
	var req SurveyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.CreateSurvey(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "ikm_surveys", r.ID, nil, r)
	response.Created(c, "Terima kasih, survei tersimpan", r)
}

// IKMSummary: GET /customer-care/ikm/summary?date_from=&date_to=&unit_id=
func (h *Controller) IKMSummary(c *gin.Context) {
	from, to, err := period(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.IKMSummary(c.Request.Context(), from, to, response.QueryInt64(c, "unit_id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// ---------------------------------------------------------------- Pengingat kontrol

// ListReminders: GET /customer-care/reminders?date_from=&date_to=&status=&patient_id=
func (h *Controller) ListReminders(c *gin.Context) {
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
		t := from.AddDate(0, 0, 30)
		to = &t
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.ListReminders(c.Request.Context(), ReminderQuery{DateFrom: *from, DateTo: *to,
		Status: strings.ToUpper(c.Query("status")), PatientID: response.QueryInt64(c, "patient_id"), Page: p.Page, PerPage: p.PerPage})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// CreateReminder: POST /customer-care/reminders
func (h *Controller) CreateReminder(c *gin.Context) {
	var req ReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.CreateReminder(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "control_reminders", r.ID, nil, r)
	response.Created(c, "Pengingat kontrol dijadwalkan", r)
}

// SetReminderStatus: PATCH /customer-care/reminders/:id/status
func (h *Controller) SetReminderStatus(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ReminderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.SetReminderStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "control_reminders", id, nil, gin.H{"status": req.Status})
	response.OK(c, "Status pengingat diperbarui", r)
}

// ---------------------------------------------------------------- Lookup

// LookupUsers: GET /customer-care/assignees?search=
func (h *Controller) LookupUsers(c *gin.Context) {
	items, err := h.svc.LookupUsers(c.Request.Context(), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// LookupUnits: GET /customer-care/units?search=
func (h *Controller) LookupUnits(c *gin.Context) {
	items, err := h.svc.LookupUnits(c.Request.Context(), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

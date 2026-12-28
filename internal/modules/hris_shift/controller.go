package hris_shift

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul hris_shift.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// dateRange membaca date_from/date_to; default minggu berjalan (Senin-Minggu).
func dateRange(c *gin.Context) (time.Time, time.Time, error) {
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
		wd := int(today.Weekday())
		if wd == 0 {
			wd = 7
		}
		f := today.AddDate(0, 0, -(wd - 1))
		from = &f
	}
	if to == nil {
		t := from.AddDate(0, 0, 6)
		to = &t
	}
	return *from, *to, nil
}

// ---------------------------------------------------------------- Pola

// ListPatterns: GET /hris/shift-patterns?active=true
func (h *Controller) ListPatterns(c *gin.Context) {
	active := response.QueryBool(c, "active")
	items, err := h.svc.ListPatterns(c.Request.Context(), active != nil && *active)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// CreatePattern: POST /hris/shift-patterns
func (h *Controller) CreatePattern(c *gin.Context) {
	var req ShiftPatternRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.CreatePattern(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "shift_patterns", p.ID, nil, p)
	response.Created(c, "Pola shift ditambahkan", p)
}

// UpdatePattern: PUT /hris/shift-patterns/:id
func (h *Controller) UpdatePattern(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ShiftPatternRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.UpdatePattern(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "shift_patterns", id, nil, p)
	response.OK(c, "Pola shift diperbarui", p)
}

// DeletePattern: DELETE /hris/shift-patterns/:id
func (h *Controller) DeletePattern(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeletePattern(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "shift_patterns", id, nil, nil)
	response.OK(c, "Pola shift dihapus", nil)
}

// ---------------------------------------------------------------- Roster

// ListShifts: GET /hris/shifts?date_from=&date_to=&employee_id=&unit_id=&shift_pattern_id=&status=&search=
func (h *Controller) ListShifts(c *gin.Context) {
	from, to, err := dateRange(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.ListShifts(c.Request.Context(), RosterQuery{
		DateFrom: from, DateTo: to, EmployeeID: response.QueryInt64(c, "employee_id"), UnitID: response.QueryInt64(c, "unit_id"),
		PatternID: response.QueryInt64(c, "shift_pattern_id"), Status: c.Query("status"), Search: p.Search, Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// CreateShift: POST /hris/shifts
func (h *Controller) CreateShift(c *gin.Context) {
	var req ShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	s, err := h.svc.CreateShift(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employee_shifts", s.ID, nil, s)
	response.Created(c, "Jadwal shift ditambahkan", s)
}

// BulkCreateShifts: POST /hris/shifts/bulk
func (h *Controller) BulkCreateShifts(c *gin.Context) {
	var req BulkShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	res, err := h.svc.BulkCreateShifts(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "BULK_CREATE")
	middleware.SetAudit(c, "employee_shifts", nil, nil, gin.H{"request": req, "created": res.Created, "skipped": len(res.Skipped)})
	response.Created(c, "Roster dibuat", res)
}

// UpdateShift: PUT /hris/shifts/:id
func (h *Controller) UpdateShift(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req UpdateShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	s, err := h.svc.UpdateShift(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employee_shifts", id, nil, s)
	response.OK(c, "Jadwal shift diperbarui", s)
}

// DeleteShift: DELETE /hris/shifts/:id
func (h *Controller) DeleteShift(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteShift(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employee_shifts", id, nil, nil)
	response.OK(c, "Jadwal shift dihapus", nil)
}

// ---------------------------------------------------------------- Presensi

// ListAttendances: GET /hris/attendances?date_from=&date_to=&employee_id=&unit_id=&status=&search=
func (h *Controller) ListAttendances(c *gin.Context) {
	from, to, err := dateRange(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.ListAttendances(c.Request.Context(), AttendanceQuery{
		DateFrom: from, DateTo: to, EmployeeID: response.QueryInt64(c, "employee_id"), UnitID: response.QueryInt64(c, "unit_id"),
		Status: c.Query("status"), Search: p.Search, Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// CheckIn: POST /hris/attendances/check-in
func (h *Controller) CheckIn(c *gin.Context) {
	var req CheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.CheckIn(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CHECK_IN")
	middleware.SetAudit(c, "attendances", a.ID, nil, a)
	response.Created(c, "Check-in tercatat", a)
}

// CheckOut: POST /hris/attendances/check-out
func (h *Controller) CheckOut(c *gin.Context) {
	var req CheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.CheckOut(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CHECK_OUT")
	middleware.SetAudit(c, "attendances", a.ID, nil, a)
	response.OK(c, "Check-out tercatat", a)
}

// RecordManual: POST /hris/attendances
func (h *Controller) RecordManual(c *gin.Context) {
	var req ManualAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.RecordManual(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "attendances", a.ID, nil, a)
	response.Created(c, "Presensi manual tercatat", a)
}

// UpdateAttendance: PUT /hris/attendances/:id
func (h *Controller) UpdateAttendance(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ManualAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.UpdateAttendance(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CORRECTION")
	middleware.SetAudit(c, "attendances", id, nil, a)
	response.OK(c, "Presensi dikoreksi", a)
}

// ---------------------------------------------------------------- Tukar shift

// ListSwaps: GET /hris/shift-swaps?status=&employee_id=
func (h *Controller) ListSwaps(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListSwaps(c.Request.Context(), c.Query("status"), response.QueryInt64(c, "employee_id"), p.Page, p.PerPage)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// CreateSwap: POST /hris/shift-swaps
func (h *Controller) CreateSwap(c *gin.Context) {
	var req SwapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	s, err := h.svc.CreateSwap(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "shift_swap_requests", s.ID, nil, s)
	response.Created(c, "Permohonan tukar shift diajukan", s)
}

func (h *Controller) swapAction(c *gin.Context, action string) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var (
		s   *SwapResponse
		msg string
	)
	switch action {
	case "APPROVE":
		s, err = h.svc.ApproveSwap(c.Request.Context(), id, middleware.UserID(c))
		msg = "Tukar shift disetujui"
	case "REJECT":
		s, err = h.svc.RejectSwap(c.Request.Context(), id, middleware.UserID(c))
		msg = "Tukar shift ditolak"
	default:
		s, err = h.svc.CancelSwap(c.Request.Context(), id)
		msg = "Permohonan tukar shift dibatalkan"
	}
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, action)
	middleware.SetAudit(c, "shift_swap_requests", id, nil, s)
	response.OK(c, msg, s)
}

// ApproveSwap: POST /hris/shift-swaps/:id/approve
func (h *Controller) ApproveSwap(c *gin.Context) { h.swapAction(c, "APPROVE") }

// RejectSwap: POST /hris/shift-swaps/:id/reject
func (h *Controller) RejectSwap(c *gin.Context) { h.swapAction(c, "REJECT") }

// CancelSwap: POST /hris/shift-swaps/:id/cancel
func (h *Controller) CancelSwap(c *gin.Context) { h.swapAction(c, "CANCEL") }

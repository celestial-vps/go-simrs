package surgery

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul surgery.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) detailResponse(c *gin.Context, d *ScheduleDetail, err error, msg string, created bool) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "or_schedules", d.ID, nil, d)
	if created {
		response.Created(c, msg, d)
		return
	}
	response.OK(c, msg, d)
}

// Rooms: GET /ok/rooms
func (h *Controller) Rooms(c *gin.Context) {
	rows, err := h.svc.Rooms(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Board: GET /ok/board?date=YYYY-MM-DD
func (h *Controller) Board(c *gin.Context) {
	d, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	date := response.Today()
	if d != nil {
		date = *d
	}
	rows, err := h.svc.Board(c.Request.Context(), date)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Candidates: GET /ok/candidates?search=
func (h *Controller) Candidates(c *gin.Context) {
	rows, err := h.svc.Candidates(c.Request.Context(), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Staff: GET /ok/staff?search=&role=SURGEON|ANESTHESIOLOGIST|CLINICAL
func (h *Controller) Staff(c *gin.Context) {
	rows, err := h.svc.Staff(c.Request.Context(), c.Query("search"), c.Query("role"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// ChecklistTemplate: GET /ok/checklist-template
func (h *Controller) ChecklistTemplate(c *gin.Context) {
	response.OK(c, "OK", h.svc.ChecklistTemplate())
}

// Schedules: GET /ok/schedules?from=&to=&room_id=&status=&search=
func (h *Controller) Schedules(c *gin.Context) {
	from, err := response.QueryDate(c, "from")
	if err != nil {
		response.Fail(c, err)
		return
	}
	to, err := response.QueryDate(c, "to")
	if err != nil {
		response.Fail(c, err)
		return
	}
	q := ScheduleQuery{From: response.Today(), RoomID: response.QueryInt64(c, "room_id"), Status: c.Query("status"), Search: c.Query("search")}
	if from != nil {
		q.From = *from
	}
	q.To = q.From.AddDate(0, 0, 7)
	if to != nil {
		q.To = to.AddDate(0, 0, 1)
	}
	if !q.To.After(q.From) {
		response.Fail(c, response.BadRequest("Tanggal akhir harus ≥ tanggal awal"))
		return
	}
	rows, err := h.svc.Schedules(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Detail: GET /ok/schedules/:id
func (h *Controller) Detail(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	d, err := h.svc.Detail(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", d)
}

// Create: POST /ok/schedules
func (h *Controller) Create(c *gin.Context) {
	var req ScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	d, err := h.svc.Create(c.Request.Context(), req, middleware.UserID(c))
	msg := ""
	if d != nil {
		msg = "Jadwal operasi " + d.ScheduleNo + " dibuat"
	}
	h.detailResponse(c, d, err, msg, true)
}

// Update: PUT /ok/schedules/:id
func (h *Controller) Update(c *gin.Context) {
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
	d, err := h.svc.Update(c.Request.Context(), id, req)
	h.detailResponse(c, d, err, "Jadwal operasi diperbarui", false)
}

// ChangeStatus: POST /ok/schedules/:id/status
func (h *Controller) ChangeStatus(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req StatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "STATUS_"+req.Status)
	d, err := h.svc.ChangeStatus(c.Request.Context(), id, req, middleware.UserID(c))
	h.detailResponse(c, d, err, "Status operasi: "+req.Status, false)
}

// ReplaceTeam: PUT /ok/schedules/:id/team
func (h *Controller) ReplaceTeam(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req TeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	d, err := h.svc.ReplaceTeam(c.Request.Context(), id, req)
	h.detailResponse(c, d, err, "Tim operasi diperbarui", false)
}

// SaveChecklist: PUT /ok/schedules/:id/checklists/:phase
func (h *Controller) SaveChecklist(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ChecklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "SSC_"+c.Param("phase"))
	d, err := h.svc.SaveChecklist(c.Request.Context(), id, c.Param("phase"), req, middleware.UserID(c))
	msg := "Checklist tersimpan"
	if req.Complete {
		msg = "Checklist " + c.Param("phase") + " lengkap dan dikunci"
	}
	h.detailResponse(c, d, err, msg, false)
}

// SaveReport: PUT /ok/schedules/:id/report
func (h *Controller) SaveReport(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	d, err := h.svc.SaveReport(c.Request.Context(), id, req, middleware.UserID(c))
	h.detailResponse(c, d, err, "Draf laporan operasi tersimpan", false)
}

// SignReport: POST /ok/schedules/:id/report/sign
func (h *Controller) SignReport(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "SIGN")
	d, err := h.svc.SignReport(c.Request.Context(), id, middleware.UserID(c))
	h.detailResponse(c, d, err, "Laporan operasi ditandatangani (FINAL)", false)
}

// Implants: GET /ok/implants?search=
func (h *Controller) Implants(c *gin.Context) {
	rows, err := h.svc.Implants(c.Request.Context(), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// AddImplant: POST /ok/schedules/:id/implants
func (h *Controller) AddImplant(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ImplantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	d, err := h.svc.AddImplant(c.Request.Context(), id, req)
	h.detailResponse(c, d, err, "Implan "+req.SerialNumber+" tercatat", true)
}

// ExplantImplant: POST /ok/implants/:implantId/explant
func (h *Controller) ExplantImplant(c *gin.Context) {
	id, err := response.ParseID(c, "implantId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	row, err := h.svc.ExplantImplant(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "EXPLANT")
	middleware.SetAudit(c, "implant_records", id, nil, row)
	response.OK(c, "Implan tercatat dilepas pada "+time.Now().Format("02/01/2006 15:04"), row)
}

// DeleteImplant: DELETE /ok/implants/:implantId
func (h *Controller) DeleteImplant(c *gin.Context) {
	id, err := response.ParseID(c, "implantId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	scheduleID, err := h.svc.DeleteImplant(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "implant_records", id, nil, nil)
	response.OK(c, "Catatan implan dihapus", gin.H{"or_schedule_id": scheduleID})
}

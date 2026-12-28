package nutrition

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul nutrition.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// DietTypes: GET /gizi/diet-types
func (h *Controller) DietTypes(c *gin.Context) {
	rows, err := h.svc.DietTypes(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Wards: GET /gizi/wards
func (h *Controller) Wards(c *gin.Context) {
	rows, err := h.svc.Wards(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Patients: GET /gizi/patients?ward_id=&search=
func (h *Controller) Patients(c *gin.Context) {
	rows, err := h.svc.Patients(c.Request.Context(), response.QueryInt64(c, "ward_id"), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// History: GET /gizi/registrations/:id/diet-orders
func (h *Controller) History(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows, err := h.svc.History(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Order: POST /gizi/diet-orders
func (h *Controller) Order(c *gin.Context) {
	var req DietOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.Order(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "patient_diet_orders", p.DietOrderID, nil, p)
	response.Created(c, "Order diet tersimpan", p)
}

// Stop: POST /gizi/diet-orders/:id/stop
func (h *Controller) Stop(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req StopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.Stop(c.Request.Context(), id, req.Status)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "STOP_DIET")
	middleware.SetAudit(c, "patient_diet_orders", id, nil, req)
	response.OK(c, "Order diet dihentikan", p)
}

// Generate: POST /gizi/meals/generate
func (h *Controller) Generate(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	d, err := response.ParseDate("date", req.Date)
	if err != nil {
		response.Fail(c, err)
		return
	}
	res, err := h.svc.Generate(c.Request.Context(), d)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "GENERATE_MEALS")
	middleware.SetAudit(c, "meal_services", nil, nil, res)
	response.OK(c, "Jadwal saji dibuat", res)
}

// Meals: GET /gizi/meals?date=&meal_time=&ward_id=&status=
func (h *Controller) Meals(c *gin.Context) {
	d, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	q := MealQuery{Date: response.Today(), MealTime: c.Query("meal_time"), WardID: response.QueryInt64(c, "ward_id"), Status: c.Query("status")}
	if d != nil {
		q.Date = *d
	}
	res, err := h.svc.Meals(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", res)
}

// UpdateMeal: PATCH /gizi/meals/:id
func (h *Controller) UpdateMeal(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req MealUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	row, err := h.svc.UpdateMeal(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "meal_services", id, nil, row)
	response.OK(c, "Saji diperbarui", row)
}

// BulkStatus: POST /gizi/meals/bulk-status
func (h *Controller) BulkStatus(c *gin.Context) {
	var req BulkStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	n, err := h.svc.BulkStatus(c.Request.Context(), req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "BULK_"+req.Status)
	middleware.SetAudit(c, "meal_services", nil, nil, req)
	response.OK(c, "Status diperbarui", gin.H{"updated": n})
}

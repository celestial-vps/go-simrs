package doctor_salary

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul doctor_salary.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// ---------------------------------------------------------------- Skema gaji

// ListConfigs: GET /payroll-config/doctor-salaries?search=&scheme_type=&active_only=&employee_id=
func (h *Controller) ListConfigs(c *gin.Context) {
	p := response.ParsePage(c)
	active := response.QueryBool(c, "active_only")
	items, total, err := h.svc.ListConfigs(c.Request.Context(), SalaryConfigQuery{
		Search: p.Search, SchemeType: c.Query("scheme_type"), ActiveOnly: active != nil && *active,
		EmployeeID: response.QueryInt64(c, "employee_id"), Page: p.Page, PerPage: p.PerPage, SortBy: p.SortBy, SortDir: p.SortDir,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GetConfig: GET /payroll-config/doctor-salaries/:id
func (h *Controller) GetConfig(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.GetConfig(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// ActiveConfig: GET /payroll-config/employees/:id/doctor-salary
func (h *Controller) ActiveConfig(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.ActiveConfig(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// CreateConfig: POST /payroll-config/doctor-salaries
func (h *Controller) CreateConfig(c *gin.Context) {
	var req SalaryConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.CreateConfig(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_salary_configs", r.ID, nil, r)
	response.Created(c, "Konfigurasi gaji dokter disimpan", r)
}

// UpdateConfig: PUT /payroll-config/doctor-salaries/:id
func (h *Controller) UpdateConfig(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req SalaryConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetConfig(c.Request.Context(), id)
	r, err := h.svc.UpdateConfig(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_salary_configs", id, old, r)
	response.OK(c, "Konfigurasi gaji dokter diperbarui", r)
}

// DeleteConfig: DELETE /payroll-config/doctor-salaries/:id
func (h *Controller) DeleteConfig(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetConfig(c.Request.Context(), id)
	if err := h.svc.DeleteConfig(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_salary_configs", id, old, nil)
	response.OK(c, "Konfigurasi gaji dokter dihapus", nil)
}

// Simulate: POST /payroll-config/doctor-salaries/simulate
func (h *Controller) Simulate(c *gin.Context) {
	var req SimulateSalaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.Simulate(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// ---------------------------------------------------------------- Aturan jasa medis

// ListFeeRules: GET /payroll-config/doctor-fee-rules?employee_id=&role_type=&active_only=
func (h *Controller) ListFeeRules(c *gin.Context) {
	p := response.ParsePage(c)
	active := response.QueryBool(c, "active_only")
	items, total, err := h.svc.ListFeeRules(c.Request.Context(), FeeRuleQuery{
		EmployeeID: response.QueryInt64(c, "employee_id"), RoleType: c.Query("role_type"), ActiveOnly: active != nil && *active,
		Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// CreateFeeRule: POST /payroll-config/doctor-fee-rules
func (h *Controller) CreateFeeRule(c *gin.Context) {
	var req FeeRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.CreateFeeRule(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_fee_rules", r.ID, nil, r)
	response.Created(c, "Aturan jasa medis disimpan", r)
}

// UpdateFeeRule: PUT /payroll-config/doctor-fee-rules/:id
func (h *Controller) UpdateFeeRule(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req FeeRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.UpdateFeeRule(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_fee_rules", id, nil, r)
	response.OK(c, "Aturan jasa medis diperbarui", r)
}

// DeleteFeeRule: DELETE /payroll-config/doctor-fee-rules/:id
func (h *Controller) DeleteFeeRule(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteFeeRule(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "doctor_fee_rules", id, nil, nil)
	response.OK(c, "Aturan jasa medis dihapus", nil)
}

// ---------------------------------------------------------------- Remunerasi

// ListIndices: GET /payroll-config/remun-indices?category=&active_only=
func (h *Controller) ListIndices(c *gin.Context) {
	active := response.QueryBool(c, "active_only")
	items, err := h.svc.ListIndices(c.Request.Context(), c.Query("category"), active != nil && *active)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// CreateIndex: POST /payroll-config/remun-indices
func (h *Controller) CreateIndex(c *gin.Context) {
	var req RemunIndexRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.CreateIndex(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "remun_indices", r.ID, nil, r)
	response.Created(c, "Indeks remunerasi disimpan", r)
}

// UpdateIndex: PUT /payroll-config/remun-indices/:id
func (h *Controller) UpdateIndex(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req RemunIndexRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.UpdateIndex(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "remun_indices", id, nil, r)
	response.OK(c, "Indeks remunerasi diperbarui", r)
}

// DeleteIndex: DELETE /payroll-config/remun-indices/:id
func (h *Controller) DeleteIndex(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteIndex(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "remun_indices", id, nil, nil)
	response.OK(c, "Indeks remunerasi dihapus", nil)
}

// EmployeeIndices: GET /payroll-config/employees/:id/remun-indices
func (h *Controller) EmployeeIndices(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	items, err := h.svc.EmployeeIndices(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// SetEmployeeIndices: PUT /payroll-config/employees/:id/remun-indices
func (h *Controller) SetEmployeeIndices(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req SetEmployeeIndicesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	items, err := h.svc.SetEmployeeIndices(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employee_remun_indices", id, nil, req)
	response.OK(c, "Indeks poin pegawai disimpan", items)
}

// PointsSummary: GET /payroll-config/remun-points?search=&unit_id=&as_of=
func (h *Controller) PointsSummary(c *gin.Context) {
	p := response.ParsePage(c)
	asOf, err := response.QueryDate(c, "as_of")
	if err != nil {
		response.Fail(c, err)
		return
	}
	q := RemunPointsQuery{Search: p.Search, UnitID: response.QueryInt64(c, "unit_id"), Page: p.Page, PerPage: p.PerPage}
	if asOf != nil {
		q.AsOf = *asOf
	}
	items, total, err := h.svc.PointsSummary(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// ListKPI: GET /payroll-config/remun-kpi?year=&month=
func (h *Controller) ListKPI(c *gin.Context) {
	items, err := h.svc.ListKPI(c.Request.Context(), response.QueryInt(c, "year", 0), response.QueryInt(c, "month", 0))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// SetKPI: PUT /payroll-config/remun-kpi
func (h *Controller) SetKPI(c *gin.Context) {
	var req SetKPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	items, err := h.svc.SetKPI(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "remun_kpi_scores", nil, nil, req)
	response.OK(c, "Nilai KPI disimpan", items)
}

// SimulateRemun: POST /payroll-config/remun/simulate
func (h *Controller) SimulateRemun(c *gin.Context) {
	var req SimulateRemunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.SimulateRemun(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

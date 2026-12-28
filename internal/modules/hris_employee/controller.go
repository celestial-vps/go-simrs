package hris_employee

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul hris_employee.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// ListEmployees: GET /hris/employees
func (h *Controller) ListEmployees(c *gin.Context) {
	p := response.ParsePage(c)
	doctors := response.QueryBool(c, "doctors_only")
	items, total, err := h.svc.ListEmployees(c.Request.Context(), ListEmployeesQuery{
		Search: p.Search, EmployeeType: c.Query("employee_type"), Profession: c.Query("profession"), Status: c.Query("status"),
		UnitID: response.QueryInt64(c, "unit_id"), DepartmentID: response.QueryInt64(c, "department_id"),
		DoctorsOnly: doctors != nil && *doctors,
		Page:        p.Page, PerPage: p.PerPage, SortBy: p.SortBy, SortDir: p.SortDir,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GetEmployee: GET /hris/employees/:id
func (h *Controller) GetEmployee(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	e, err := h.svc.GetEmployee(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", e)
}

// CreateEmployee: POST /hris/employees
func (h *Controller) CreateEmployee(c *gin.Context) {
	var req EmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	e, err := h.svc.CreateEmployee(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employees", e.ID, nil, e)
	response.Created(c, "Pegawai berhasil ditambahkan", e)
}

// UpdateEmployee: PUT /hris/employees/:id
func (h *Controller) UpdateEmployee(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req EmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetEmployee(c.Request.Context(), id)
	e, err := h.svc.UpdateEmployee(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employees", id, old, e)
	response.OK(c, "Data pegawai diperbarui", e)
}

// DeleteEmployee: DELETE /hris/employees/:id
func (h *Controller) DeleteEmployee(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetEmployee(c.Request.Context(), id)
	if err := h.svc.DeleteEmployee(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employees", id, old, nil)
	response.OK(c, "Data pegawai dihapus", nil)
}

// PracticeStatus: GET /hris/employees/:id/practice-status
func (h *Controller) PracticeStatus(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	ps, err := h.svc.PracticeStatus(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", ps)
}

// ListCredentials: GET /hris/employees/:id/credentials
func (h *Controller) ListCredentials(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	items, err := h.svc.ListCredentials(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// CreateCredential: POST /hris/employees/:id/credentials
func (h *Controller) CreateCredential(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req CredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	cr, err := h.svc.CreateCredential(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employee_credentials", cr.ID, nil, cr)
	response.Created(c, "Kredensial ditambahkan", cr)
}

// UpdateCredential: PUT /hris/credentials/:id
func (h *Controller) UpdateCredential(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req CredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	cr, err := h.svc.UpdateCredential(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employee_credentials", id, nil, cr)
	response.OK(c, "Kredensial diperbarui", cr)
}

// DeleteCredential: DELETE /hris/credentials/:id
func (h *Controller) DeleteCredential(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteCredential(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "employee_credentials", id, nil, nil)
	response.OK(c, "Kredensial dihapus", nil)
}

// ListExpiring: GET /hris/credentials/expiring?within_days=180&include_expired=true
func (h *Controller) ListExpiring(c *gin.Context) {
	p := response.ParsePage(c)
	inc := response.QueryBool(c, "include_expired")
	items, total, err := h.svc.ListExpiring(c.Request.Context(), ExpiryQuery{
		WithinDays: response.QueryInt(c, "within_days", DefaultExpiryWindowDays), CredentialType: c.Query("credential_type"),
		IncludeExpired: inc == nil || *inc, UnitID: response.QueryInt64(c, "unit_id"), Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// ExpirySummary: GET /hris/credentials/expiry-summary
func (h *Controller) ExpirySummary(c *gin.Context) {
	s, err := h.svc.ExpirySummary(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", s)
}

// RunExpiryCheck: POST /hris/credentials/run-expiry-check
func (h *Controller) RunExpiryCheck(c *gin.Context) {
	res, err := h.svc.RunExpiryCheck(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "RUN_EXPIRY_CHECK")
	middleware.SetAudit(c, "employee_credentials", nil, nil, res)
	response.OK(c, "Pengecekan masa berlaku izin selesai", res)
}

// Lookups: GET /hris/lookups (unit & departemen)
func (h *Controller) Lookups(c *gin.Context) {
	data, err := h.svc.Lookups(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", data)
}

// Polyclinics: GET /hris/polyclinics?search=
func (h *Controller) Polyclinics(c *gin.Context) {
	data, err := h.svc.Polyclinics(c.Request.Context(), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", data)
}

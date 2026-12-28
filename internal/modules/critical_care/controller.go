package critical_care

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul critical_care.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

func queryTime(c *gin.Context, name string) (*time.Time, error) {
	raw := c.Query(name)
	if raw == "" {
		return nil, nil
	}
	t, err := clinical.ParseTime(name, &raw)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Wards: GET /icu/wards
func (h *Controller) Wards(c *gin.Context) {
	rows, err := h.svc.Wards(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Patients: GET /icu/patients?ward_id=&search=
func (h *Controller) Patients(c *gin.Context) {
	rows, err := h.svc.Patients(c.Request.Context(), response.QueryInt64(c, "ward_id"), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Patient: GET /icu/registrations/:id
func (h *Controller) Patient(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.Patient(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", p)
}

// Flowsheets: GET /icu/registrations/:id/flowsheet?from=&to=
func (h *Controller) Flowsheets(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	from, err := queryTime(c, "from")
	if err != nil {
		response.Fail(c, err)
		return
	}
	to, err := queryTime(c, "to")
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows, err := h.svc.Flowsheets(c.Request.Context(), id, from, to)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// SaveFlowsheet: POST /icu/registrations/:id/flowsheet
func (h *Controller) SaveFlowsheet(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req FlowsheetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	row, err := h.svc.SaveFlowsheet(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "icu_flowsheets", row.ID, nil, row)
	response.OK(c, "Flowsheet jam "+row.RecordedAt.Local().Format("15:04")+" tersimpan", row)
}

// DeleteFlowsheet: DELETE /icu/flowsheet/:rowId
func (h *Controller) DeleteFlowsheet(c *gin.Context) {
	id, err := response.ParseID(c, "rowId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteFlowsheet(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "icu_flowsheets", id, nil, nil)
	response.OK(c, "Baris flowsheet dihapus", nil)
}

// Fluids: GET /icu/registrations/:id/fluids?date=YYYY-MM-DD
func (h *Controller) Fluids(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	d, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	sum, err := h.svc.Fluids(c.Request.Context(), id, d)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", sum)
}

// AddFluid: POST /icu/registrations/:id/fluids
func (h *Controller) AddFluid(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req FluidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	sum, err := h.svc.AddFluid(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "fluid_balance_entries", id, nil, req)
	response.Created(c, "Cairan "+req.Direction+" tercatat", sum)
}

// DeleteFluid: DELETE /icu/fluids/:rowId
func (h *Controller) DeleteFluid(c *gin.Context) {
	id, err := response.ParseID(c, "rowId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	regID, err := h.svc.DeleteFluid(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "fluid_balance_entries", id, nil, nil)
	response.OK(c, "Entri cairan dihapus", gin.H{"registration_id": regID})
}

// Ventilators: GET /icu/registrations/:id/ventilator
func (h *Controller) Ventilators(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows, err := h.svc.Ventilators(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// AddVentilator: POST /icu/registrations/:id/ventilator
func (h *Controller) AddVentilator(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req VentilatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	row, err := h.svc.AddVentilator(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "ventilator_records", row.ID, nil, row)
	response.Created(c, "Catatan ventilator tersimpan", row)
}

// Scores: GET /icu/registrations/:id/scores?type=
func (h *Controller) Scores(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows, err := h.svc.Scores(c.Request.Context(), id, c.Query("type"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// AddScore: POST /icu/registrations/:id/scores
func (h *Controller) AddScore(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	row, err := h.svc.AddScore(c.Request.Context(), id, req, middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "clinical_scores", row.ID, nil, row)
	response.Created(c, req.ScoreType+" tersimpan", row)
}

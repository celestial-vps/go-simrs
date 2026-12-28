package queue

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul queue.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// Clusters: GET /queue/clusters
func (h *Controller) Clusters(c *gin.Context) {
	items, err := h.svc.Clusters(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// Board: GET /queue/board?cluster_id=&stage=&polyclinic_id=&date=
func (h *Controller) Board(c *gin.Context) {
	clusterID := response.QueryInt64(c, "cluster_id")
	if clusterID <= 0 {
		response.Fail(c, response.BadRequest("cluster_id wajib diisi"))
		return
	}
	date, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if date == nil {
		t := response.Today()
		date = &t
	}
	b, err := h.svc.Board(c.Request.Context(), clusterID, *date, strings.ToUpper(c.Query("stage")), response.QueryInt64(c, "polyclinic_id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", b)
}

// List: GET /queue/tickets?date=&cluster_id=&stage=&polyclinic_id=&status=&search=
func (h *Controller) List(c *gin.Context) {
	date, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if date == nil {
		t := response.Today()
		date = &t
	}
	p := response.ParsePage(c)
	items, total, err := h.svc.List(c.Request.Context(), TicketQuery{
		Date: *date, ClusterID: response.QueryInt64(c, "cluster_id"), Stage: strings.ToUpper(c.Query("stage")),
		PolyclinicID: response.QueryInt64(c, "polyclinic_id"), Status: strings.ToUpper(c.Query("status")),
		Search: p.Search, Page: p.Page, PerPage: p.PerPage,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// Get: GET /queue/tickets/:id
func (h *Controller) Get(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	t, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", t)
}

// Issue: POST /queue/tickets
func (h *Controller) Issue(c *gin.Context) {
	var req IssueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	t, err := h.svc.Issue(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "queue_tickets", t.ID, nil, t)
	response.Created(c, "Tiket antrean "+t.TicketNo, t)
}

// CallNext: POST /queue/call-next
func (h *Controller) CallNext(c *gin.Context) {
	var req CallNextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	t, err := h.svc.CallNext(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "CALL")
	middleware.SetAudit(c, "queue_tickets", t.ID, nil, gin.H{"ticket_no": t.TicketNo, "counter_id": t.CounterID})
	response.OK(c, "Memanggil "+t.TicketNo, t)
}

type recallRequest struct {
	CounterID *int64 `json:"counter_id"`
}

func (h *Controller) action(c *gin.Context, name string) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var (
		t   *TicketResponse
		msg string
	)
	switch name {
	case "RECALL":
		var req recallRequest
		_ = c.ShouldBindJSON(&req)
		t, err = h.svc.Recall(c.Request.Context(), id, req.CounterID)
		msg = "Memanggil ulang"
	case "SERVE":
		t, err = h.svc.Serve(c.Request.Context(), id)
		msg = "Tiket sedang dilayani"
	case "SKIP":
		t, err = h.svc.Skip(c.Request.Context(), id)
		msg = "Tiket dilewati"
	case "FINISH":
		t, err = h.svc.Finish(c.Request.Context(), id)
		msg = "Tiket selesai"
	default:
		t, err = h.svc.Cancel(c.Request.Context(), id)
		msg = "Tiket dibatalkan"
	}
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, name)
	middleware.SetAudit(c, "queue_tickets", id, nil, gin.H{"ticket_no": t.TicketNo, "status": t.Status})
	response.OK(c, msg, t)
}

// Recall: POST /queue/tickets/:id/recall
func (h *Controller) Recall(c *gin.Context) { h.action(c, "RECALL") }

// Serve: POST /queue/tickets/:id/serve
func (h *Controller) Serve(c *gin.Context) { h.action(c, "SERVE") }

// Skip: POST /queue/tickets/:id/skip
func (h *Controller) Skip(c *gin.Context) { h.action(c, "SKIP") }

// Finish: POST /queue/tickets/:id/finish
func (h *Controller) Finish(c *gin.Context) { h.action(c, "FINISH") }

// Cancel: POST /queue/tickets/:id/cancel
func (h *Controller) Cancel(c *gin.Context) { h.action(c, "CANCEL") }

// Advance: POST /queue/tickets/:id/advance
func (h *Controller) Advance(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req AdvanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	t, err := h.svc.Advance(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "ADVANCE")
	middleware.SetAudit(c, "queue_tickets", t.ID, gin.H{"from_ticket_id": id}, t)
	response.Created(c, "Tiket tahap "+t.Stage+" diterbitkan: "+t.TicketNo, t)
}

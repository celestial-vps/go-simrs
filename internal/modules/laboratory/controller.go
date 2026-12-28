package laboratory

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul laboratory.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) order(c *gin.Context, d *OrderDetail, err error, msg string, created bool) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "lab_orders", d.ID, nil, d)
	if created {
		response.Created(c, msg, d)
		return
	}
	response.OK(c, msg, d)
}

func (h *Controller) blood(c *gin.Context, d *BloodRequestDetail, err error, msg string, created bool) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "blood_requests", d.ID, nil, d)
	if created {
		response.Created(c, msg, d)
		return
	}
	response.OK(c, msg, d)
}

func bind[T any](c *gin.Context) (*T, bool) {
	var req T
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return nil, false
	}
	return &req, true
}

func id(c *gin.Context, name string) (int64, bool) {
	v, err := response.ParseID(c, name)
	if err != nil {
		response.Fail(c, err)
		return 0, false
	}
	return v, true
}

// Tests: GET /lab/tests?search=&discipline=
func (h *Controller) Tests(c *gin.Context) {
	rows, err := h.svc.Tests(c.Request.Context(), c.Query("search"), c.Query("discipline"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Patients: GET /lab/patients?search=
func (h *Controller) Patients(c *gin.Context) {
	rows, err := h.svc.ActivePatients(c.Request.Context(), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Orders: GET /lab/orders?registration_id=&status=&date=&search=&active=
func (h *Controller) Orders(c *gin.Context) {
	d, err := response.QueryDate(c, "date")
	if err != nil {
		response.Fail(c, err)
		return
	}
	active := response.QueryBool(c, "active")
	q := OrderQuery{RegistrationID: response.QueryInt64(c, "registration_id"), Status: c.Query("status"), Date: d, Search: c.Query("search"),
		Active: active != nil && *active}
	rows, err := h.svc.Orders(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// CreateOrder: POST /lab/orders
func (h *Controller) CreateOrder(c *gin.Context) {
	req, ok := bind[OrderRequest](c)
	if !ok {
		return
	}
	d, err := h.svc.CreateOrder(c.Request.Context(), *req, middleware.UserID(c))
	msg := ""
	if d != nil {
		msg = "Order lab " + d.OrderNo + " dibuat"
	}
	h.order(c, d, err, msg, true)
}

// Detail: GET /lab/orders/:id
func (h *Controller) Detail(c *gin.Context) {
	oid, ok := id(c, "id")
	if !ok {
		return
	}
	d, err := h.svc.Detail(c.Request.Context(), oid)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", d)
}

// Cancel: POST /lab/orders/:id/cancel
func (h *Controller) Cancel(c *gin.Context) {
	oid, ok := id(c, "id")
	if !ok {
		return
	}
	req, ok := bind[CancelRequest](c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "CANCEL")
	d, err := h.svc.Cancel(c.Request.Context(), oid, req.Reason)
	h.order(c, d, err, "Order lab dibatalkan", false)
}

// Collect: POST /lab/orders/:id/collect
func (h *Controller) Collect(c *gin.Context) {
	oid, ok := id(c, "id")
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "COLLECT_SPECIMEN")
	d, err := h.svc.Collect(c.Request.Context(), oid, middleware.UserID(c))
	h.order(c, d, err, "Spesimen diambil; cetak label barcode", false)
}

// Receive: POST /lab/specimens/receive
func (h *Controller) Receive(c *gin.Context) {
	req, ok := bind[SpecimenReceiveRequest](c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "RECEIVE_SPECIMEN")
	d, err := h.svc.ReceiveSpecimen(c.Request.Context(), req.Barcode, middleware.UserID(c))
	h.order(c, d, err, "Spesimen "+req.Barcode+" diterima", false)
}

// Reject: POST /lab/specimens/:specimenId/reject
func (h *Controller) Reject(c *gin.Context) {
	sid, ok := id(c, "specimenId")
	if !ok {
		return
	}
	req, ok := bind[SpecimenRejectRequest](c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "REJECT_SPECIMEN")
	d, err := h.svc.RejectSpecimen(c.Request.Context(), sid, req.Reason)
	h.order(c, d, err, "Spesimen ditolak; ambil ulang spesimen", false)
}

// Results: PUT /lab/orders/:id/results
func (h *Controller) Results(c *gin.Context) {
	oid, ok := id(c, "id")
	if !ok {
		return
	}
	req, ok := bind[ResultsRequest](c)
	if !ok {
		return
	}
	d, err := h.svc.SaveResults(c.Request.Context(), oid, *req, middleware.UserID(c))
	h.order(c, d, err, "Hasil tersimpan", false)
}

// NotifyCritical: POST /lab/results/:resultId/notify
func (h *Controller) NotifyCritical(c *gin.Context) {
	rid, ok := id(c, "resultId")
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "NOTIFY_CRITICAL")
	d, err := h.svc.NotifyCritical(c.Request.Context(), rid)
	h.order(c, d, err, "Pelaporan nilai kritis tercatat", false)
}

// Validate: POST /lab/orders/:id/validate
func (h *Controller) Validate(c *gin.Context) {
	oid, ok := id(c, "id")
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "VALIDATE")
	d, err := h.svc.Validate(c.Request.Context(), oid, middleware.UserID(c))
	h.order(c, d, err, "Hasil lab divalidasi", false)
}

// Culture: PUT /lab/items/:itemId/culture
func (h *Controller) Culture(c *gin.Context) {
	iid, ok := id(c, "itemId")
	if !ok {
		return
	}
	req, ok := bind[CultureRequest](c)
	if !ok {
		return
	}
	d, err := h.svc.SaveCulture(c.Request.Context(), iid, *req, middleware.UserID(c))
	h.order(c, d, err, "Hasil kultur tersimpan", false)
}

// Pathology: PUT /lab/items/:itemId/pathology
func (h *Controller) Pathology(c *gin.Context) {
	iid, ok := id(c, "itemId")
	if !ok {
		return
	}
	req, ok := bind[PathologyRequest](c)
	if !ok {
		return
	}
	d, err := h.svc.SavePathology(c.Request.Context(), iid, *req, middleware.UserID(c))
	h.order(c, d, err, "Draf laporan PA tersimpan", false)
}

// SignPathology: POST /lab/items/:itemId/pathology/sign
func (h *Controller) SignPathology(c *gin.Context) {
	iid, ok := id(c, "itemId")
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "SIGN")
	d, err := h.svc.SignPathology(c.Request.Context(), iid, middleware.UserID(c))
	h.order(c, d, err, "Laporan PA ditandatangani", false)
}

// ------------------------------------------------------------ bank darah

// Stock: GET /blood/stock
func (h *Controller) Stock(c *gin.Context) {
	rows, err := h.svc.Stock(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Bags: GET /blood/bags?status=&abo_group=&rhesus=&component=&search=
func (h *Controller) Bags(c *gin.Context) {
	q := BagQuery{Status: c.Query("status"), AboGroup: c.Query("abo_group"), Rhesus: c.Query("rhesus"), Component: c.Query("component"), Search: c.Query("search")}
	rows, err := h.svc.Bags(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// ReceiveBag: POST /blood/bags
func (h *Controller) ReceiveBag(c *gin.Context) {
	req, ok := bind[BagRequest](c)
	if !ok {
		return
	}
	b, err := h.svc.ReceiveBag(c.Request.Context(), *req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "blood_bags", b.ID, nil, b)
	response.Created(c, "Kantong "+b.BagNo+" masuk stok", b)
}

// DiscardBag: POST /blood/bags/:bagId/discard
func (h *Controller) DiscardBag(c *gin.Context) {
	bid, ok := id(c, "bagId")
	if !ok {
		return
	}
	req, ok := bind[DiscardRequest](c)
	if !ok {
		return
	}
	b, err := h.svc.DiscardBag(c.Request.Context(), bid, *req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "DISCARD")
	middleware.SetAudit(c, "blood_bags", bid, nil, gin.H{"status": req.Status, "reason": req.Reason})
	response.OK(c, "Kantong "+b.BagNo+" dicatat "+req.Status, b)
}

// Requests: GET /blood/requests?status=&search=
func (h *Controller) Requests(c *gin.Context) {
	rows, err := h.svc.BloodRequests(c.Request.Context(), c.Query("status"), c.Query("search"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// CreateRequest: POST /blood/requests
func (h *Controller) CreateRequest(c *gin.Context) {
	req, ok := bind[BloodRequestInput](c)
	if !ok {
		return
	}
	d, err := h.svc.CreateBloodRequest(c.Request.Context(), *req, middleware.UserID(c))
	msg := ""
	if d != nil {
		msg = "Permintaan darah " + d.RequestNo + " diajukan"
	}
	h.blood(c, d, err, msg, true)
}

// RequestDetail: GET /blood/requests/:id
func (h *Controller) RequestDetail(c *gin.Context) {
	rid, ok := id(c, "id")
	if !ok {
		return
	}
	d, err := h.svc.BloodRequestDetail(c.Request.Context(), rid)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", d)
}

// Compatible: GET /blood/requests/:id/compatible
func (h *Controller) Compatible(c *gin.Context) {
	rid, ok := id(c, "id")
	if !ok {
		return
	}
	rows, err := h.svc.CompatibleBags(c.Request.Context(), rid)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", rows)
}

// Crossmatch: POST /blood/requests/:id/crossmatch
func (h *Controller) Crossmatch(c *gin.Context) {
	rid, ok := id(c, "id")
	if !ok {
		return
	}
	req, ok := bind[CrossmatchInput](c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "CROSSMATCH")
	d, err := h.svc.Crossmatch(c.Request.Context(), rid, *req, middleware.UserID(c))
	msg := "Crossmatch tercatat: COMPATIBLE"
	if req.MajorResult != "COMPATIBLE" || req.MinorResult != "COMPATIBLE" {
		msg = "Crossmatch INKOMPATIBEL; pilih kantong lain"
	}
	h.blood(c, d, err, msg, false)
}

// Issue: POST /blood/requests/:id/issue
func (h *Controller) Issue(c *gin.Context) {
	rid, ok := id(c, "id")
	if !ok {
		return
	}
	req, ok := bind[IssueRequest](c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "ISSUE")
	d, err := h.svc.Issue(c.Request.Context(), rid, *req)
	h.blood(c, d, err, "Kantong darah dikeluarkan", false)
}

// Transfuse: POST /blood/requests/:id/transfusions
func (h *Controller) Transfuse(c *gin.Context) {
	rid, ok := id(c, "id")
	if !ok {
		return
	}
	req, ok := bind[TransfusionRequest](c)
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "TRANSFUSE")
	d, err := h.svc.Transfuse(c.Request.Context(), rid, *req, middleware.UserID(c))
	h.blood(c, d, err, "Transfusi tercatat", true)
}

// CancelRequest: POST /blood/requests/:id/cancel
func (h *Controller) CancelRequest(c *gin.Context) {
	rid, ok := id(c, "id")
	if !ok {
		return
	}
	middleware.SetAuditAction(c, "CANCEL")
	d, err := h.svc.CancelBloodRequest(c.Request.Context(), rid)
	h.blood(c, d, err, "Permintaan darah dibatalkan", false)
}

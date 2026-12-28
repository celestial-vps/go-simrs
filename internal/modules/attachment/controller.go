package attachment

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul attachment.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

// allowed memeriksa permission pengguna terhadap aturan tabel pemilik.
func allowed(c *gin.Context, ownerTable string, write bool) bool {
	rule, ok := Owners[ownerTable]
	if !ok {
		return false
	}
	perms := rule.ViewPerms
	if write {
		perms = rule.WritePerms
	}
	for _, p := range perms {
		if middleware.HasPermission(c, p) {
			return true
		}
	}
	return false
}

// List: GET /attachments?owner_table=&owner_id=&category=
func (h *Controller) List(c *gin.Context) {
	owner := c.Query("owner_table")
	ownerID := response.QueryInt64(c, "owner_id")
	if ownerID <= 0 {
		response.Fail(c, response.BadRequest("owner_id wajib diisi"))
		return
	}
	if !allowed(c, owner, false) {
		response.Fail(c, response.ErrForbidden)
		return
	}
	items, err := h.svc.List(c.Request.Context(), owner, ownerID, c.Query("category"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// Upload: POST /attachments (multipart: file, owner_table, owner_id, category)
func (h *Controller) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxFileSize+(1<<20))
	owner := c.PostForm("owner_table")
	ownerID, _ := strconv.ParseInt(c.PostForm("owner_id"), 10, 64)
	if ownerID <= 0 {
		response.Fail(c, response.Unprocessable("owner_id wajib diisi", map[string]string{"owner_id": "Wajib diisi"}))
		return
	}
	if !allowed(c, owner, true) {
		response.Fail(c, response.ErrForbidden)
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, response.Unprocessable("Berkas wajib diunggah (maks. 10 MB)", map[string]string{"file": "Wajib diisi"}))
		return
	}
	if fh.Size > MaxFileSize {
		response.Fail(c, response.Unprocessable("Berkas terlalu besar", map[string]string{"file": "Maksimal 10 MB"}))
		return
	}
	f, err := fh.Open()
	if err != nil {
		response.Fail(c, err)
		return
	}
	defer f.Close()
	content, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		response.Fail(c, err)
		return
	}
	res, err := h.svc.Upload(c.Request.Context(), UploadInput{OwnerTable: owner, OwnerID: ownerID, Category: c.PostForm("category"),
		FileName: fh.Filename, Content: content, UploadedBy: middleware.UserID(c)})
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "UPLOAD")
	middleware.SetAudit(c, "attachments", res.ID, nil, res)
	response.Created(c, "Berkas diunggah", res)
}

// Download: GET /attachments/:id/download
func (h *Controller) Download(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	a, path, err := h.svc.Open(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if !allowed(c, a.OwnerTable, false) {
		response.Fail(c, response.ErrForbidden)
		return
	}
	ct := "application/octet-stream"
	if a.MimeType != nil {
		ct = *a.MimeType
	}
	disposition := "inline"
	if c.Query("download") == "1" {
		disposition = "attachment"
	}
	c.Header("Content-Type", ct)
	c.Header("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": a.FileName}))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.File(path)
}

// Delete: DELETE /attachments/:id
func (h *Controller) Delete(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	a, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if !allowed(c, a.OwnerTable, true) {
		response.Fail(c, response.ErrForbidden)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "attachments", id, a, nil)
	response.OK(c, "Lampiran dihapus", nil)
}

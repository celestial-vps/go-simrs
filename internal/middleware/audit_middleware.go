package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const maxAuditBody = 64 * 1024

// AuditLog memetakan tabel audit_logs.
type AuditLog struct {
	ID         int64     `gorm:"primaryKey"`
	UserID     *int64    `gorm:"column:user_id"`
	Username   string    `gorm:"column:username"`
	RoleCode   string    `gorm:"column:role_code"`
	Action     string    `gorm:"column:action"`
	Module     string    `gorm:"column:module"`
	TableRef   string    `gorm:"column:table_name"`
	RecordID   string    `gorm:"column:record_id"`
	OldData    *string   `gorm:"column:old_data;type:jsonb"`
	NewData    *string   `gorm:"column:new_data;type:jsonb"`
	HTTPMethod string    `gorm:"column:http_method"`
	Path       string    `gorm:"column:path"`
	StatusCode int       `gorm:"column:status_code"`
	IPAddress  string    `gorm:"column:ip_address"`
	UserAgent  string    `gorm:"column:user_agent"`
	RequestID  string    `gorm:"column:request_id"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

// TableName memetakan struct ke tabel audit_logs.
func (AuditLog) TableName() string { return "audit_logs" }

var sensitiveKeys = map[string]struct{}{
	"password": {}, "new_password": {}, "old_password": {}, "current_password": {}, "confirm_password": {},
	"password_hash": {}, "access_token": {}, "refresh_token": {}, "token": {}, "secret": {}, "signature": {},
	"patient_signature": {}, "witness_signature": {}, "pin": {},
}

// AuditMiddleware mencatat seluruh mutasi (POST/PUT/PATCH/DELETE) ke audit_logs setelah handler selesai.
// Body request dibatasi 64 KB dan field sensitif disamarkan. Penulisan dilakukan di goroutine
// agar tidak menambah latensi respons; kegagalan hanya dicatat ke log aplikasi.
func AuditMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			c.Next()
			return
		}

		var bodyCopy []byte
		if c.Request.Body != nil && strings.Contains(c.GetHeader("Content-Type"), "application/json") {
			limited, _ := io.ReadAll(io.LimitReader(c.Request.Body, maxAuditBody+1))
			rest, _ := io.ReadAll(c.Request.Body)
			full := append(limited, rest...)
			c.Request.Body = io.NopCloser(bytes.NewReader(full))
			if len(limited) <= maxAuditBody {
				bodyCopy = limited
			}
		}

		c.Next()

		entry := AuditLog{
			Username:   Username(c),
			RoleCode:   RoleCode(c),
			Action:     auditAction(c, method),
			Module:     moduleFromPath(c.Request.URL.Path),
			HTTPMethod: method,
			Path:       truncate(c.Request.URL.Path, 300),
			StatusCode: c.Writer.Status(),
			IPAddress:  c.ClientIP(),
			UserAgent:  truncate(c.Request.UserAgent(), 300),
			CreatedAt:  time.Now(),
		}
		if uid := UserID(c); uid > 0 {
			entry.UserID = &uid
		}
		if rid, ok := c.Get(CtxRequestID); ok {
			entry.RequestID, _ = rid.(string)
		}
		if t, ok := c.Get(CtxAuditTable); ok {
			entry.TableRef, _ = t.(string)
		} else {
			entry.TableRef = entry.Module
		}
		if id, ok := c.Get(CtxAuditRecordID); ok {
			entry.RecordID = toString(id)
		} else if p := c.Param("id"); p != "" {
			entry.RecordID = p
		}
		if old, ok := c.Get(CtxAuditOld); ok {
			entry.OldData = redactJSON(old)
		}
		if nw, ok := c.Get(CtxAuditNew); ok {
			entry.NewData = redactJSON(nw)
		} else if len(bodyCopy) > 0 {
			entry.NewData = redactJSON(json.RawMessage(bodyCopy))
		}

		go func(e AuditLog) {
			if err := db.Create(&e).Error; err != nil {
				log.Printf("audit: gagal menyimpan audit log: %v", err)
			}
		}(entry)
	}
}

func auditAction(c *gin.Context, method string) string {
	if v, ok := c.Get(CtxAuditAction); ok {
		if s, _ := v.(string); s != "" {
			return s
		}
	}
	switch method {
	case http.MethodPost:
		return "CREATE"
	case http.MethodPut, http.MethodPatch:
		return "UPDATE"
	case http.MethodDelete:
		return "DELETE"
	}
	return method
}

// moduleFromPath mengambil segmen setelah /api/v1/.
func moduleFromPath(path string) string {
	const prefix = "/api/v1/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(path, prefix)
	if i := strings.Index(rest, "/"); i >= 0 {
		rest = rest[:i]
	}
	return strings.ReplaceAll(rest, "-", "_")
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case int64:
		return strconv.FormatInt(t, 10)
	case int:
		return strconv.Itoa(t)
	case uint:
		return strconv.FormatUint(uint64(t), 10)
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// redactJSON mengubah nilai apa pun menjadi JSON dengan field sensitif disamarkan.
func redactJSON(v any) *string {
	var raw []byte
	switch t := v.(type) {
	case json.RawMessage:
		raw = t
	case []byte:
		raw = t
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return nil
		}
		raw = b
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil
	}
	out, err := json.Marshal(redact(generic))
	if err != nil {
		return nil
	}
	s := string(out)
	return &s
}

func redact(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if _, bad := sensitiveKeys[strings.ToLower(k)]; bad {
				t[k] = "***"
				continue
			}
			t[k] = redact(val)
		}
		return t
	case []any:
		for i := range t {
			t[i] = redact(t[i])
		}
		return t
	default:
		return v
	}
}

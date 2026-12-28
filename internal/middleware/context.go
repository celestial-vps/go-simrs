// Package middleware berisi middleware Gin: CORS, request id, autentikasi JWT+Redis, RBAC, dan audit trail.
package middleware

import (
	"github.com/gin-gonic/gin"
)

// Key di gin.Context.
const (
	CtxUserID      = "auth.user_id"
	CtxUsername    = "auth.username"
	CtxRoleID      = "auth.role_id"
	CtxRoleCode    = "auth.role_code"
	CtxSessionID   = "auth.session_id"
	CtxPermissions = "auth.permissions" // map[string]struct{}

	CtxRequestID = "request_id"

	// Dapat diisi handler agar audit trail akurat.
	CtxAuditTable    = "audit.table"
	CtxAuditRecordID = "audit.record_id"
	CtxAuditOld      = "audit.old_data"
	CtxAuditNew      = "audit.new_data"
	CtxAuditAction   = "audit.action"
)

// UserID membaca user id hasil AuthMiddleware (0 bila tidak ada).
func UserID(c *gin.Context) int64 {
	v, _ := c.Get(CtxUserID)
	id, _ := v.(int64)
	return id
}

// Username membaca username.
func Username(c *gin.Context) string {
	v, _ := c.Get(CtxUsername)
	s, _ := v.(string)
	return s
}

// RoleCode membaca kode role.
func RoleCode(c *gin.Context) string {
	v, _ := c.Get(CtxRoleCode)
	s, _ := v.(string)
	return s
}

// SessionID membaca session id (jti).
func SessionID(c *gin.Context) string {
	v, _ := c.Get(CtxSessionID)
	s, _ := v.(string)
	return s
}

// HasPermission memeriksa permission pada konteks request.
func HasPermission(c *gin.Context, code string) bool {
	v, ok := c.Get(CtxPermissions)
	if !ok {
		return false
	}
	set, ok := v.(map[string]struct{})
	if !ok {
		return false
	}
	_, found := set[code]
	return found
}

// SetAudit memberi tahu AuditMiddleware tabel, id rekaman, dan data lama/baru untuk request ini.
// Panggil dari service/controller sebelum merespons.
func SetAudit(c *gin.Context, table string, recordID any, oldData, newData any) {
	c.Set(CtxAuditTable, table)
	if recordID != nil {
		c.Set(CtxAuditRecordID, recordID)
	}
	if oldData != nil {
		c.Set(CtxAuditOld, oldData)
	}
	if newData != nil {
		c.Set(CtxAuditNew, newData)
	}
}

// SetAuditAction menimpa aksi audit default (mis. APPROVE, RESET_PASSWORD).
func SetAuditAction(c *gin.Context, action string) { c.Set(CtxAuditAction, action) }

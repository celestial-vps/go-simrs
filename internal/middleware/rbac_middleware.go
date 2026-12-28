package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// RequirePermission mewajibkan user memiliki permission tertentu (format "modul.aksi").
func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !HasPermission(c, code) {
			response.Abort(c, http.StatusForbidden, "Anda tidak memiliki izin: "+code)
			return
		}
		c.Next()
	}
}

// RequireAnyPermission lolos bila user punya salah satu permission.
func RequireAnyPermission(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, code := range codes {
			if HasPermission(c, code) {
				c.Next()
				return
			}
		}
		response.Abort(c, http.StatusForbidden, "Anda tidak memiliki izin untuk aksi ini")
	}
}

// RequireAllPermissions lolos hanya bila user punya semua permission.
func RequireAllPermissions(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, code := range codes {
			if !HasPermission(c, code) {
				response.Abort(c, http.StatusForbidden, "Anda tidak memiliki izin: "+code)
				return
			}
		}
		c.Next()
	}
}

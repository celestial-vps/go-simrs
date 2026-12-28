package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/pkg/jwt"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// AuthMiddleware memverifikasi JWT Bearer (signature, expiry, tipe access) lalu memastikan
// sesi (jti) masih aktif di Redis. Permission pada sesi dimuat ke konteks untuk RBAC.
func AuthMiddleware(manager *jwt.Manager, sessions *jwt.SessionStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.Abort(c, http.StatusUnauthorized, "Token autentikasi tidak ditemukan")
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))

		claims, err := manager.ParseAccess(token)
		if err != nil {
			msg := "Token tidak valid"
			if errors.Is(err, jwt.ErrExpiredToken) {
				msg = "Token kedaluwarsa"
			}
			response.Abort(c, http.StatusUnauthorized, msg)
			return
		}

		sess, err := sessions.Get(c.Request.Context(), claims.UserID, claims.SessionID())
		if err != nil {
			if errors.Is(err, jwt.ErrSessionNotFound) {
				response.Abort(c, http.StatusUnauthorized, "Sesi telah berakhir, silakan login kembali")
				return
			}
			_ = c.Error(err)
			response.Abort(c, http.StatusServiceUnavailable, "Penyimpanan sesi tidak tersedia")
			return
		}

		perms := make(map[string]struct{}, len(sess.Permissions))
		for _, p := range sess.Permissions {
			perms[p] = struct{}{}
		}

		c.Set(CtxUserID, sess.UserID)
		c.Set(CtxUsername, sess.Username)
		c.Set(CtxRoleID, sess.RoleID)
		c.Set(CtxRoleCode, sess.RoleCode)
		c.Set(CtxSessionID, sess.SessionID)
		c.Set(CtxPermissions, perms)
		c.Next()
	}
}

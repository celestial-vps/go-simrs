package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul auth.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

func clientInfo(c *gin.Context) ClientInfo {
	rid, _ := c.Get(middleware.CtxRequestID)
	id, _ := rid.(string)
	return ClientInfo{IP: c.ClientIP(), UserAgent: c.Request.UserAgent(), RequestID: id}
}

// Login godoc: POST /api/v1/auth/login
func (h *Controller) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	res, err := h.svc.Login(c.Request.Context(), req, clientInfo(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "Login berhasil", res)
}

// Refresh godoc: POST /api/v1/auth/refresh
func (h *Controller) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	res, err := h.svc.Refresh(c.Request.Context(), req, clientInfo(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "Token diperbarui", res)
}

// Logout godoc: POST /api/v1/auth/logout
func (h *Controller) Logout(c *gin.Context) {
	if err := h.svc.Logout(c.Request.Context(), middleware.UserID(c), middleware.SessionID(c), clientInfo(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "Logout berhasil", nil)
}

// Profile godoc: GET /api/v1/auth/profile
func (h *Controller) Profile(c *gin.Context) {
	p, err := h.svc.Profile(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", p)
}

// Menus godoc: GET /api/v1/auth/menus
func (h *Controller) Menus(c *gin.Context) {
	menus, err := h.svc.Menus(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	if menus == nil {
		menus = []MenuNode{}
	}
	response.OK(c, "OK", menus)
}

// ChangePassword godoc: POST /api/v1/auth/change-password
func (h *Controller) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.ChangePassword(c.Request.Context(), middleware.UserID(c), middleware.SessionID(c), req, clientInfo(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "Password berhasil diubah", nil)
}

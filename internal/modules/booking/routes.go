package booking

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint booking.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	view := middleware.RequireAnyPermission("booking.view", "registrasi.view")

	g := v1.Group("/bookings")
	g.GET("", view, ctrl.List)
	g.GET("/by-code/:code", view, ctrl.GetByCode)
	g.GET("/:id", view, ctrl.Get)
	g.POST("", perm("booking.create"), ctrl.Create)
	g.POST("/no-show", perm("booking.update"), ctrl.MarkNoShow)
	g.POST("/:id/check-in", middleware.RequireAnyPermission("booking.update", "registrasi.create", "antrean.create"), ctrl.CheckIn)
	g.POST("/:id/cancel", perm("booking.update"), ctrl.Cancel)
}

package registration

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint registrasi kunjungan.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	g := v1.Group("/registrations")
	g.GET("", middleware.RequireAnyPermission("registrasi.view", "adt.view", "antrean.view"), ctrl.List)
	g.GET("/:id", middleware.RequireAnyPermission("registrasi.view", "adt.view", "antrean.view"), ctrl.Get)
	g.POST("", perm("registrasi.create"), ctrl.Create)
	g.PATCH("/:id", perm("registrasi.update"), ctrl.Update)
	g.POST("/:id/cancel", middleware.RequireAnyPermission("registrasi.delete", "registrasi.update"), ctrl.Cancel)
}

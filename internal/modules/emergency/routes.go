package emergency

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint IGD.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	g := v1.Group("/igd")
	g.GET("/board", perm("igd.view"), ctrl.Board)
	g.PUT("/registrations/:id/triage", middleware.RequireAnyPermission("igd.triage", "igd.create"), ctrl.Triage)
	g.POST("/registrations/:id/seen", middleware.RequireAnyPermission("igd.update", "igd.create"), ctrl.SeenByDoctor)
	g.GET("/activations", middleware.RequireAnyPermission("igd.view", "icu.view", "ranap.view"), ctrl.Activations)
	g.POST("/activations", perm("igd.activate_code"), ctrl.Activate)
	g.POST("/activations/:id", middleware.RequireAnyPermission("igd.activate_code", "igd.update"), ctrl.UpdateActivation)
}

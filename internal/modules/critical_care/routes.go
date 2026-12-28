package critical_care

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint perawatan intensif.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	view := middleware.RequireAnyPermission("icu.view", "ranap.view", "igd.view")
	write := middleware.RequireAnyPermission("icu.create", "icu.update")
	g := v1.Group("/icu")
	g.GET("/wards", view, ctrl.Wards)
	g.GET("/patients", view, ctrl.Patients)
	g.GET("/registrations/:id", view, ctrl.Patient)
	g.GET("/registrations/:id/flowsheet", view, ctrl.Flowsheets)
	g.POST("/registrations/:id/flowsheet", write, ctrl.SaveFlowsheet)
	g.DELETE("/flowsheet/:rowId", middleware.RequirePermission("icu.delete"), ctrl.DeleteFlowsheet)
	g.GET("/registrations/:id/fluids", view, ctrl.Fluids)
	g.POST("/registrations/:id/fluids", middleware.RequireAnyPermission("icu.create", "icu.update", "ranap.create"), ctrl.AddFluid)
	g.DELETE("/fluids/:rowId", middleware.RequireAnyPermission("icu.delete", "ranap.delete"), ctrl.DeleteFluid)
	g.GET("/registrations/:id/ventilator", view, ctrl.Ventilators)
	g.POST("/registrations/:id/ventilator", write, ctrl.AddVentilator)
	g.GET("/registrations/:id/scores", view, ctrl.Scores)
	g.POST("/registrations/:id/scores", middleware.RequireAnyPermission("icu.create", "ranap.create", "igd.create", "rme.create"), ctrl.AddScore)
}

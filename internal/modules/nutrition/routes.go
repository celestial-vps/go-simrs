package nutrition

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint instalasi gizi.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	anyOf := middleware.RequireAnyPermission
	view := anyOf("gizi.view", "ranap.view")
	g := v1.Group("/gizi")
	g.GET("/diet-types", view, ctrl.DietTypes)
	g.GET("/wards", view, ctrl.Wards)
	g.GET("/patients", view, ctrl.Patients)
	g.GET("/registrations/:id/diet-orders", view, ctrl.History)
	g.POST("/diet-orders", anyOf("gizi.create", "ranap.create"), ctrl.Order)
	g.POST("/diet-orders/:id/stop", anyOf("gizi.update", "ranap.update"), ctrl.Stop)
	g.POST("/meals/generate", anyOf("gizi.create", "gizi.update"), ctrl.Generate)
	g.GET("/meals", middleware.RequirePermission("gizi.view"), ctrl.Meals)
	g.PATCH("/meals/:id", anyOf("gizi.update", "ranap.update"), ctrl.UpdateMeal)
	g.POST("/meals/bulk-status", middleware.RequirePermission("gizi.update"), ctrl.BulkStatus)
}

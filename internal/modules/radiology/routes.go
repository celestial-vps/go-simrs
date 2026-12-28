package radiology

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint radiologi.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	anyOf := middleware.RequireAnyPermission
	view := anyOf("radiologi.view", "rme.view", "igd.view", "ranap.view", "icu.view", "operasi.view")
	order := anyOf("radiologi.create", "rme.create", "igd.create", "ranap.create", "icu.create")
	tech := anyOf("radiologi.create", "radiologi.update")

	g := v1.Group("/rad")
	g.GET("/exams", view, ctrl.Exams)
	g.GET("/orders", view, ctrl.Orders)
	g.POST("/orders", order, ctrl.Create)
	g.GET("/orders/:id", view, ctrl.Detail)
	g.POST("/orders/:id/schedule", tech, ctrl.Schedule)
	g.POST("/orders/:id/start", tech, ctrl.Start)
	g.POST("/orders/:id/perform", tech, ctrl.Perform)
	g.PUT("/orders/:id/report", middleware.RequirePermission("radiologi.update"), ctrl.SaveReport)
	g.POST("/orders/:id/report/sign", middleware.RequirePermission("radiologi.approve"), ctrl.SignReport)
	g.POST("/orders/:id/report/addendum", middleware.RequirePermission("radiologi.approve"), ctrl.Addendum)
	g.POST("/orders/:id/cancel", anyOf("radiologi.delete", "radiologi.update", "rme.update"), ctrl.Cancel)
}

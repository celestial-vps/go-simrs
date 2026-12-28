package queue

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint antrean.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	view := middleware.RequireAnyPermission("antrean.view", "registrasi.view")
	call := middleware.RequireAnyPermission("antrean.call", "antrean.update")

	g := v1.Group("/queue")
	g.GET("/clusters", view, ctrl.Clusters)
	g.GET("/board", view, ctrl.Board)
	g.GET("/tickets", view, ctrl.List)
	g.GET("/tickets/:id", view, ctrl.Get)
	g.POST("/tickets", middleware.RequireAnyPermission("antrean.create", "registrasi.create"), ctrl.Issue)
	g.POST("/call-next", call, ctrl.CallNext)
	g.POST("/tickets/:id/recall", call, ctrl.Recall)
	g.POST("/tickets/:id/serve", call, ctrl.Serve)
	g.POST("/tickets/:id/skip", call, ctrl.Skip)
	g.POST("/tickets/:id/finish", call, ctrl.Finish)
	g.POST("/tickets/:id/cancel", perm("antrean.update"), ctrl.Cancel)
	g.POST("/tickets/:id/advance", call, ctrl.Advance)
}

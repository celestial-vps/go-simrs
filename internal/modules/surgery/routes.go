package surgery

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint Instalasi Bedah Sentral.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	view := middleware.RequireAnyPermission("operasi.view", "ranap.view", "rme.view")
	g := v1.Group("/ok")
	g.GET("/rooms", view, ctrl.Rooms)
	g.GET("/board", perm("operasi.view"), ctrl.Board)
	g.GET("/candidates", middleware.RequireAnyPermission("operasi.create", "operasi.update"), ctrl.Candidates)
	g.GET("/staff", middleware.RequireAnyPermission("operasi.create", "operasi.update"), ctrl.Staff)
	g.GET("/checklist-template", view, ctrl.ChecklistTemplate)
	g.GET("/schedules", perm("operasi.view"), ctrl.Schedules)
	g.GET("/schedules/:id", view, ctrl.Detail)
	g.POST("/schedules", perm("operasi.create"), ctrl.Create)
	g.PUT("/schedules/:id", perm("operasi.update"), ctrl.Update)
	g.POST("/schedules/:id/status", perm("operasi.update"), ctrl.ChangeStatus)
	g.PUT("/schedules/:id/team", perm("operasi.update"), ctrl.ReplaceTeam)
	g.PUT("/schedules/:id/checklists/:phase", perm("operasi.update"), ctrl.SaveChecklist)
	g.PUT("/schedules/:id/report", perm("operasi.update"), ctrl.SaveReport)
	g.POST("/schedules/:id/report/sign", perm("operasi.approve"), ctrl.SignReport)
	g.GET("/implants", perm("operasi.view"), ctrl.Implants)
	g.POST("/schedules/:id/implants", perm("operasi.update"), ctrl.AddImplant)
	g.POST("/implants/:implantId/explant", perm("operasi.update"), ctrl.ExplantImplant)
	g.DELETE("/implants/:implantId", perm("operasi.delete"), ctrl.DeleteImplant)
}

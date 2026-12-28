package adt

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint ADT.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	view := middleware.RequireAnyPermission("adt.view", "bed.view")

	g := v1.Group("/adt")
	g.GET("/bed-map", view, ctrl.BedMap)
	g.GET("/wards", view, ctrl.Wards)
	g.PATCH("/beds/:id/status", middleware.RequireAnyPermission("bed.update", "adt.update"), ctrl.SetBedStatus)

	g.GET("/reservations", view, ctrl.ListReservations)
	g.POST("/reservations", middleware.RequireAnyPermission("adt.create", "bed.create"), ctrl.Reserve)
	g.POST("/reservations/:id/cancel", middleware.RequireAnyPermission("adt.update", "bed.update"), ctrl.CancelReservation)

	g.GET("/admissions", view, ctrl.ListAdmissions)
	g.GET("/admissions/:id", view, ctrl.GetAdmission)
	g.POST("/admissions", perm("adt.create"), ctrl.Admit)
	g.POST("/admissions/:id/transfer", perm("adt.update"), ctrl.Transfer)
	g.PUT("/admissions/:id/discharge-plan", perm("adt.update"), ctrl.SaveDischargePlan)
	g.POST("/admissions/:id/discharge", perm("adt.update"), ctrl.Discharge)
	g.POST("/admissions/:id/cancel", perm("adt.delete"), ctrl.CancelAdmission)
}

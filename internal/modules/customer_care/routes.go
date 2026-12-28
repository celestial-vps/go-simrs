package customer_care

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint customer care.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	g := v1.Group("/customer-care")

	g.GET("/assignees", perm("customer_care.view"), ctrl.LookupUsers)
	g.GET("/units", perm("customer_care.view"), ctrl.LookupUnits)

	g.GET("/complaints", perm("customer_care.view"), ctrl.ListComplaints)
	g.GET("/complaints/summary", perm("customer_care.view"), ctrl.ComplaintSummary)
	g.GET("/complaints/:id", perm("customer_care.view"), ctrl.GetComplaint)
	g.POST("/complaints", perm("customer_care.create"), ctrl.CreateComplaint)
	g.PUT("/complaints/:id", perm("customer_care.update"), ctrl.UpdateComplaint)
	g.POST("/complaints/:id/assign", perm("customer_care.update"), ctrl.AssignComplaint)
	g.POST("/complaints/:id/resolve", perm("customer_care.update"), ctrl.ResolveComplaint)
	g.POST("/complaints/:id/close", perm("customer_care.approve"), ctrl.CloseComplaint)
	g.POST("/complaints/:id/escalate", perm("customer_care.update"), ctrl.EscalateComplaint)
	g.DELETE("/complaints/:id", perm("customer_care.delete"), ctrl.DeleteComplaint)

	g.GET("/ikm/elements", perm("customer_care.view"), ctrl.IKMElements)
	g.GET("/ikm/summary", perm("customer_care.view"), ctrl.IKMSummary)
	g.GET("/ikm", perm("customer_care.view"), ctrl.ListSurveys)
	g.POST("/ikm", perm("customer_care.create"), ctrl.CreateSurvey)

	g.GET("/reminders", perm("customer_care.view"), ctrl.ListReminders)
	g.POST("/reminders", middleware.RequireAnyPermission("customer_care.create", "registrasi.create"), ctrl.CreateReminder)
	g.PATCH("/reminders/:id/status", perm("customer_care.update"), ctrl.SetReminderStatus)
}

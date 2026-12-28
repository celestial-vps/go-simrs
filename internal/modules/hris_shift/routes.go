package hris_shift

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint shift, presensi, dan tukar shift. v1 sudah memakai AuthMiddleware.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	g := v1.Group("/hris")

	g.GET("/shift-patterns", middleware.RequireAnyPermission("shift.view", "presensi.view"), ctrl.ListPatterns)
	g.POST("/shift-patterns", perm("shift.create"), ctrl.CreatePattern)
	g.PUT("/shift-patterns/:id", perm("shift.update"), ctrl.UpdatePattern)
	g.DELETE("/shift-patterns/:id", perm("shift.delete"), ctrl.DeletePattern)

	g.GET("/shifts", middleware.RequireAnyPermission("shift.view", "presensi.view"), ctrl.ListShifts)
	g.POST("/shifts", perm("shift.create"), ctrl.CreateShift)
	g.POST("/shifts/bulk", perm("shift.create"), ctrl.BulkCreateShifts)
	g.PUT("/shifts/:id", perm("shift.update"), ctrl.UpdateShift)
	g.DELETE("/shifts/:id", perm("shift.delete"), ctrl.DeleteShift)

	g.GET("/attendances", perm("presensi.view"), ctrl.ListAttendances)
	g.POST("/attendances/check-in", perm("presensi.create"), ctrl.CheckIn)
	g.POST("/attendances/check-out", perm("presensi.create"), ctrl.CheckOut)
	g.POST("/attendances", perm("presensi.create"), ctrl.RecordManual)
	g.PUT("/attendances/:id", perm("presensi.update"), ctrl.UpdateAttendance)

	g.GET("/shift-swaps", perm("shift.view"), ctrl.ListSwaps)
	g.POST("/shift-swaps", middleware.RequireAnyPermission("shift.create", "shift.update"), ctrl.CreateSwap)
	g.POST("/shift-swaps/:id/approve", perm("shift.approve"), ctrl.ApproveSwap)
	g.POST("/shift-swaps/:id/reject", perm("shift.approve"), ctrl.RejectSwap)
	g.POST("/shift-swaps/:id/cancel", middleware.RequireAnyPermission("shift.update", "shift.approve"), ctrl.CancelSwap)
}

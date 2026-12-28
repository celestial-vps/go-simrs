package hris_employee

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint /hris (pegawai & kredensial). v1 sudah memakai AuthMiddleware.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	g := v1.Group("/hris")

	g.GET("/lookups", middleware.RequireAnyPermission("pegawai.view", "shift.view", "gaji_dokter.view", "remunerasi.view"), ctrl.Lookups)
	g.GET("/polyclinics", middleware.RequireAnyPermission("pegawai.view", "gaji_dokter.view"), ctrl.Polyclinics)

	g.GET("/employees", middleware.RequireAnyPermission("pegawai.view", "shift.view", "gaji_dokter.view", "remunerasi.view"), ctrl.ListEmployees)
	g.POST("/employees", perm("pegawai.create"), ctrl.CreateEmployee)
	g.GET("/employees/:id", perm("pegawai.view"), ctrl.GetEmployee)
	g.PUT("/employees/:id", perm("pegawai.update"), ctrl.UpdateEmployee)
	g.DELETE("/employees/:id", perm("pegawai.delete"), ctrl.DeleteEmployee)
	g.GET("/employees/:id/practice-status", middleware.RequireAnyPermission("pegawai.view", "kredensial.view", "shift.view"), ctrl.PracticeStatus)

	g.GET("/employees/:id/credentials", perm("kredensial.view"), ctrl.ListCredentials)
	g.POST("/employees/:id/credentials", perm("kredensial.create"), ctrl.CreateCredential)
	g.PUT("/credentials/:id", perm("kredensial.update"), ctrl.UpdateCredential)
	g.DELETE("/credentials/:id", perm("kredensial.delete"), ctrl.DeleteCredential)
	g.GET("/credentials/expiring", perm("kredensial.view"), ctrl.ListExpiring)
	g.GET("/credentials/expiry-summary", perm("kredensial.view"), ctrl.ExpirySummary)
	g.POST("/credentials/run-expiry-check", perm("kredensial.approve"), ctrl.RunExpiryCheck)
}

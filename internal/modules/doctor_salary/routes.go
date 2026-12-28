package doctor_salary

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint /payroll-config. v1 sudah memakai AuthMiddleware.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	g := v1.Group("/payroll-config")

	g.GET("/doctor-salaries", perm("gaji_dokter.view"), ctrl.ListConfigs)
	g.POST("/doctor-salaries", perm("gaji_dokter.create"), ctrl.CreateConfig)
	g.POST("/doctor-salaries/simulate", perm("gaji_dokter.view"), ctrl.Simulate)
	g.GET("/doctor-salaries/:id", perm("gaji_dokter.view"), ctrl.GetConfig)
	g.PUT("/doctor-salaries/:id", perm("gaji_dokter.update"), ctrl.UpdateConfig)
	g.DELETE("/doctor-salaries/:id", perm("gaji_dokter.delete"), ctrl.DeleteConfig)
	g.GET("/employees/:id/doctor-salary", perm("gaji_dokter.view"), ctrl.ActiveConfig)

	g.GET("/doctor-fee-rules", perm("jasa_medis.view"), ctrl.ListFeeRules)
	g.POST("/doctor-fee-rules", perm("jasa_medis.create"), ctrl.CreateFeeRule)
	g.PUT("/doctor-fee-rules/:id", perm("jasa_medis.update"), ctrl.UpdateFeeRule)
	g.DELETE("/doctor-fee-rules/:id", perm("jasa_medis.delete"), ctrl.DeleteFeeRule)

	g.GET("/remun-indices", perm("remunerasi.view"), ctrl.ListIndices)
	g.POST("/remun-indices", perm("remunerasi.create"), ctrl.CreateIndex)
	g.PUT("/remun-indices/:id", perm("remunerasi.update"), ctrl.UpdateIndex)
	g.DELETE("/remun-indices/:id", perm("remunerasi.delete"), ctrl.DeleteIndex)
	g.GET("/employees/:id/remun-indices", perm("remunerasi.view"), ctrl.EmployeeIndices)
	g.PUT("/employees/:id/remun-indices", perm("remunerasi.update"), ctrl.SetEmployeeIndices)
	g.GET("/remun-points", perm("remunerasi.view"), ctrl.PointsSummary)
	g.GET("/remun-kpi", perm("remunerasi.view"), ctrl.ListKPI)
	g.PUT("/remun-kpi", perm("remunerasi.update"), ctrl.SetKPI)
	g.POST("/remun/simulate", perm("remunerasi.view"), ctrl.SimulateRemun)
}

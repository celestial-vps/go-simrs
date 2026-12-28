package patient

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint EMPI. v1 sudah memakai AuthMiddleware + AuditMiddleware.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	anyPerm := middleware.RequireAnyPermission

	v1.GET("/payers", anyPerm("pasien.view", "registrasi.view", "booking.view", "adt.view"), ctrl.ListPayers)

	g := v1.Group("/patients")
	g.GET("", anyPerm("pasien.view", "registrasi.view", "booking.view", "adt.view", "customer_care.view"), ctrl.List)
	g.POST("", perm("pasien.create"), ctrl.Create)
	g.POST("/check-duplicates", anyPerm("pasien.create", "pasien.update"), ctrl.CheckDuplicates)
	g.POST("/ocr/parse", anyPerm("pasien.create", "pasien.update"), ctrl.ParseOCR)

	g.GET("/duplicates", anyPerm("pasien.merge", "pasien.view"), ctrl.ListCandidates)
	g.POST("/duplicates/scan", perm("pasien.merge"), ctrl.ScanDuplicates)
	g.PATCH("/duplicates/:id", perm("pasien.merge"), ctrl.UpdateCandidate)
	g.POST("/merge", perm("pasien.merge"), ctrl.Merge)
	g.GET("/merge-logs", perm("pasien.merge"), ctrl.ListMergeLogs)
	g.POST("/merge-logs/:id/revert", perm("pasien.merge"), ctrl.Unmerge)

	g.GET("/:id", anyPerm("pasien.view", "registrasi.view", "booking.view", "adt.view"), ctrl.Get)
	g.PUT("/:id", perm("pasien.update"), ctrl.Update)
	g.PATCH("/:id/status", perm("pasien.update"), ctrl.SetStatus)
	g.POST("/:id/deceased", anyPerm("pasien.update", "adt.update"), ctrl.MarkDeceased)
	g.DELETE("/:id", perm("pasien.delete"), ctrl.Delete)

	g.GET("/:id/insurances", anyPerm("pasien.view", "registrasi.view"), ctrl.ListInsurances)
	g.POST("/:id/insurances", anyPerm("pasien.update", "registrasi.create"), ctrl.CreateInsurance)
	g.PUT("/:id/insurances/:insuranceId", anyPerm("pasien.update", "registrasi.create"), ctrl.UpdateInsurance)
	g.DELETE("/:id/insurances/:insuranceId", perm("pasien.update"), ctrl.DeleteInsurance)

	g.GET("/:id/ocr-documents", perm("pasien.view"), ctrl.ListOCR)
	g.POST("/:id/ocr-documents", anyPerm("pasien.create", "pasien.update"), ctrl.SaveOCR)

	g.POST("/:id/wristbands", perm("pasien.print_wristband"), ctrl.PrintWristband)
	g.GET("/:id/visits", anyPerm("pasien.view", "registrasi.view"), ctrl.Visits)
}

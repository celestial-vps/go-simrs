package laboratory

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint laboratorium (/lab) dan bank darah (/blood).
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	anyOf := middleware.RequireAnyPermission
	clinicalView := anyOf("lab.view", "rme.view", "igd.view", "ranap.view", "icu.view", "operasi.view")
	order := anyOf("lab.create", "rme.create", "igd.create", "ranap.create", "icu.create")
	labWrite := anyOf("lab.create", "lab.update")

	g := v1.Group("/lab")
	g.GET("/tests", clinicalView, ctrl.Tests)
	// Pencarian pasien aktif untuk petugas lab/BDRS yang tidak memiliki akses RME.
	g.GET("/patients", anyOf("lab.view", "bank_darah.view", "rme.view", "igd.view", "ranap.view", "icu.view", "operasi.view"), ctrl.Patients)
	g.GET("/orders", clinicalView, ctrl.Orders)
	g.POST("/orders", order, ctrl.CreateOrder)
	g.GET("/orders/:id", clinicalView, ctrl.Detail)
	g.POST("/orders/:id/cancel", anyOf("lab.delete", "lab.update", "rme.update"), ctrl.Cancel)
	g.POST("/orders/:id/collect", anyOf("lab.create", "lab.update", "ranap.create", "igd.create"), ctrl.Collect)
	g.POST("/specimens/receive", labWrite, ctrl.Receive)
	g.POST("/specimens/:specimenId/reject", labWrite, ctrl.Reject)
	g.PUT("/orders/:id/results", labWrite, ctrl.Results)
	g.POST("/results/:resultId/notify", labWrite, ctrl.NotifyCritical)
	g.POST("/orders/:id/validate", middleware.RequirePermission("lab.approve"), ctrl.Validate)
	g.PUT("/items/:itemId/culture", labWrite, ctrl.Culture)
	g.PUT("/items/:itemId/pathology", labWrite, ctrl.Pathology)
	g.POST("/items/:itemId/pathology/sign", middleware.RequirePermission("lab.approve"), ctrl.SignPathology)

	bankView := anyOf("lab.view", "bank_darah.view", "ranap.view", "operasi.view", "igd.view", "icu.view")
	bankWrite := anyOf("lab.update", "bank_darah.create", "bank_darah.update")
	b := v1.Group("/blood")
	b.GET("/stock", bankView, ctrl.Stock)
	b.GET("/bags", anyOf("lab.view", "bank_darah.view"), ctrl.Bags)
	b.POST("/bags", bankWrite, ctrl.ReceiveBag)
	b.POST("/bags/:bagId/discard", anyOf("lab.delete", "bank_darah.delete"), ctrl.DiscardBag)
	b.GET("/requests", bankView, ctrl.Requests)
	b.POST("/requests", order, ctrl.CreateRequest)
	b.GET("/requests/:id", bankView, ctrl.RequestDetail)
	b.GET("/requests/:id/compatible", anyOf("lab.view", "bank_darah.view"), ctrl.Compatible)
	b.POST("/requests/:id/crossmatch", bankWrite, ctrl.Crossmatch)
	b.POST("/requests/:id/issue", bankWrite, ctrl.Issue)
	b.POST("/requests/:id/transfusions", anyOf("ranap.create", "icu.create", "igd.create", "operasi.update", "bank_darah.update", "lab.update"), ctrl.Transfuse)
	b.POST("/requests/:id/cancel", anyOf("lab.update", "bank_darah.update", "rme.update", "ranap.update"), ctrl.CancelRequest)
}

package attachment

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftarkan endpoint lampiran. Otorisasi per tabel pemilik diperiksa di controller (lihat Owners).
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	g := v1.Group("/attachments")
	g.GET("", ctrl.List)
	g.POST("", ctrl.Upload)
	g.GET("/:id/download", ctrl.Download)
	g.DELETE("/:id", ctrl.Delete)
}

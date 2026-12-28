package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftarkan endpoint /auth. authMW dipasang hanya pada endpoint yang butuh sesi.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller, authMW gin.HandlerFunc) {
	g := v1.Group("/auth")

	// Publik
	g.POST("/login", ctrl.Login)
	g.POST("/refresh", ctrl.Refresh)

	// Memerlukan access token + sesi Redis aktif
	protected := g.Group("", authMW)
	protected.POST("/logout", ctrl.Logout)
	protected.GET("/profile", ctrl.Profile)
	protected.GET("/menus", ctrl.Menus)
	protected.POST("/change-password", ctrl.ChangePassword)
}

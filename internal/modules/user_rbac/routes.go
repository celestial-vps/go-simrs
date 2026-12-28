package user_rbac

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint user, role, dan permission. v1 harus sudah memakai AuthMiddleware.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission

	users := v1.Group("/users")
	users.GET("", perm("user.view"), ctrl.ListUsers)
	users.POST("", perm("user.create"), ctrl.CreateUser)
	users.GET("/:id", perm("user.view"), ctrl.GetUser)
	users.PUT("/:id", perm("user.update"), ctrl.UpdateUser)
	users.DELETE("/:id", perm("user.delete"), ctrl.DeleteUser)
	users.PATCH("/:id/status", perm("user.update"), ctrl.SetUserStatus)
	users.POST("/:id/reset-password", perm("user.update"), ctrl.ResetPassword)
	users.GET("/:id/permission-overrides", perm("user.view"), ctrl.GetOverrides)
	users.PUT("/:id/permission-overrides", perm("user.update"), ctrl.SetOverrides)
	users.GET("/:id/sessions", perm("user.view"), ctrl.ListSessions)
	users.DELETE("/:id/sessions", perm("user.update"), ctrl.RevokeSessions)

	roles := v1.Group("/roles")
	roles.GET("", perm("role.view"), ctrl.ListRoles)
	roles.POST("", perm("role.create"), ctrl.CreateRole)
	roles.GET("/:id", perm("role.view"), ctrl.GetRole)
	roles.PUT("/:id", perm("role.update"), ctrl.UpdateRole)
	roles.DELETE("/:id", perm("role.delete"), ctrl.DeleteRole)
	roles.PUT("/:id/permissions", perm("role.update"), ctrl.SetRolePermissions)

	perms := v1.Group("/permissions")
	perms.GET("", middleware.RequireAnyPermission("role.view", "user.view"), ctrl.ListPermissions)
	perms.GET("/grouped", middleware.RequireAnyPermission("role.view", "user.view"), ctrl.GroupedPermissions)
	perms.POST("", perm("role.create"), ctrl.CreatePermission)
	perms.PUT("/:id", perm("role.update"), ctrl.UpdatePermission)
	perms.DELETE("/:id", perm("role.delete"), ctrl.DeletePermission)
}

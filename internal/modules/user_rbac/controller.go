package user_rbac

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Controller adalah HTTP handler modul user_rbac.
type Controller struct{ svc Service }

// NewController membuat Controller.
func NewController(svc Service) *Controller { return &Controller{svc: svc} }

func actorFrom(c *gin.Context) Actor {
	perms := map[string]struct{}{}
	if v, ok := c.Get(middleware.CtxPermissions); ok {
		if m, ok := v.(map[string]struct{}); ok {
			perms = m
		}
	}
	return Actor{UserID: middleware.UserID(c), RoleCode: middleware.RoleCode(c), Permissions: perms}
}

func boolQuery(c *gin.Context, name string) *bool {
	raw := c.Query(name)
	if raw == "" {
		return nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return nil
	}
	return &b
}

// ---------------------------------------------------------------- User

// ListUsers: GET /users
func (h *Controller) ListUsers(c *gin.Context) {
	p := response.ParsePage(c)
	roleID, _ := strconv.ParseInt(c.Query("role_id"), 10, 64)
	items, total, err := h.svc.ListUsers(c.Request.Context(), ListUsersQuery{
		Search: p.Search, RoleID: roleID, IsActive: boolQuery(c, "is_active"),
		Page: p.Page, PerPage: p.PerPage, SortBy: p.SortBy, SortDir: p.SortDir,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GetUser: GET /users/:id
func (h *Controller) GetUser(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	u, err := h.svc.GetUser(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", u)
}

// CreateUser: POST /users
func (h *Controller) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	u, err := h.svc.CreateUser(c.Request.Context(), actorFrom(c), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "users", u.ID, nil, u)
	response.Created(c, "User berhasil dibuat", u)
}

// UpdateUser: PUT /users/:id
func (h *Controller) UpdateUser(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetUser(c.Request.Context(), id)
	u, err := h.svc.UpdateUser(c.Request.Context(), actorFrom(c), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "users", id, old, u)
	response.OK(c, "User berhasil diperbarui", u)
}

// DeleteUser: DELETE /users/:id
func (h *Controller) DeleteUser(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetUser(c.Request.Context(), id)
	if err := h.svc.DeleteUser(c.Request.Context(), actorFrom(c), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "users", id, old, nil)
	response.OK(c, "User berhasil dihapus", nil)
}

// SetUserStatus: PATCH /users/:id/status
func (h *Controller) SetUserStatus(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req SetStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	u, err := h.svc.SetUserStatus(c.Request.Context(), actorFrom(c), id, req.IsActive)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "users", id, nil, gin.H{"is_active": req.IsActive})
	response.OK(c, "Status user diperbarui", u)
}

// ResetPassword: POST /users/:id/reset-password
func (h *Controller) ResetPassword(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	res, err := h.svc.ResetPassword(c.Request.Context(), actorFrom(c), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "RESET_PASSWORD")
	middleware.SetAudit(c, "users", id, nil, gin.H{"reset": true})
	response.OK(c, "Password direset. Sampaikan password sementara ke user.", res)
}

// GetOverrides: GET /users/:id/permission-overrides
func (h *Controller) GetOverrides(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	items, err := h.svc.GetPermissionOverrides(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// SetOverrides: PUT /users/:id/permission-overrides
func (h *Controller) SetOverrides(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req SetPermissionOverridesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetPermissionOverrides(c.Request.Context(), id)
	if err := h.svc.SetPermissionOverrides(c.Request.Context(), actorFrom(c), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "user_permission_overrides", id, old, req.Overrides)
	response.OK(c, "Override permission disimpan", nil)
}

// ListSessions: GET /users/:id/sessions
func (h *Controller) ListSessions(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	items, err := h.svc.ListSessions(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", items)
}

// RevokeSessions: DELETE /users/:id/sessions
func (h *Controller) RevokeSessions(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	n, err := h.svc.RevokeSessions(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAuditAction(c, "FORCE_LOGOUT")
	middleware.SetAudit(c, "users", id, nil, gin.H{"revoked_sessions": n})
	response.OK(c, "Sesi user dicabut", gin.H{"revoked": n})
}

// ---------------------------------------------------------------- Role

// ListRoles: GET /roles
func (h *Controller) ListRoles(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListRoles(c.Request.Context(), ListRolesQuery{
		Search: p.Search, IsActive: boolQuery(c, "is_active"), Page: p.Page, PerPage: p.PerPage, SortBy: p.SortBy, SortDir: p.SortDir,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GetRole: GET /roles/:id
func (h *Controller) GetRole(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.GetRole(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", r)
}

// CreateRole: POST /roles
func (h *Controller) CreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	r, err := h.svc.CreateRole(c.Request.Context(), actorFrom(c), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "roles", r.ID, nil, r)
	response.Created(c, "Role berhasil dibuat", r)
}

// UpdateRole: PUT /roles/:id
func (h *Controller) UpdateRole(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetRole(c.Request.Context(), id)
	r, err := h.svc.UpdateRole(c.Request.Context(), actorFrom(c), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "roles", id, old, r)
	response.OK(c, "Role berhasil diperbarui", r)
}

// DeleteRole: DELETE /roles/:id
func (h *Controller) DeleteRole(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetRole(c.Request.Context(), id)
	if err := h.svc.DeleteRole(c.Request.Context(), actorFrom(c), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "roles", id, old, nil)
	response.OK(c, "Role berhasil dihapus", nil)
}

// SetRolePermissions: PUT /roles/:id/permissions
func (h *Controller) SetRolePermissions(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req SetRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	old, _ := h.svc.GetRole(c.Request.Context(), id)
	r, err := h.svc.SetRolePermissions(c.Request.Context(), actorFrom(c), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	var oldIDs []int64
	if old != nil {
		oldIDs = old.PermissionIDs
	}
	middleware.SetAudit(c, "role_permissions", id, gin.H{"permission_ids": oldIDs}, gin.H{"permission_ids": r.PermissionIDs})
	response.OK(c, "Permission role diperbarui", r)
}

// ---------------------------------------------------------------- Permission

// ListPermissions: GET /permissions
func (h *Controller) ListPermissions(c *gin.Context) {
	p := response.ParsePage(c)
	items, total, err := h.svc.ListPermissions(c.Request.Context(), ListPermissionsQuery{
		Search: p.Search, Module: c.Query("module"), Page: p.Page, PerPage: p.PerPage, SortBy: p.SortBy, SortDir: p.SortDir,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, items, p.Page, p.PerPage, total)
}

// GroupedPermissions: GET /permissions/grouped
func (h *Controller) GroupedPermissions(c *gin.Context) {
	groups, err := h.svc.GroupedPermissions(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, "OK", groups)
}

// CreatePermission: POST /permissions
func (h *Controller) CreatePermission(c *gin.Context) {
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.CreatePermission(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "permissions", p.ID, nil, p)
	response.Created(c, "Permission berhasil dibuat", p)
}

// UpdatePermission: PUT /permissions/:id
func (h *Controller) UpdatePermission(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, err)
		return
	}
	p, err := h.svc.UpdatePermission(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "permissions", id, nil, p)
	response.OK(c, "Permission berhasil diperbarui", p)
}

// DeletePermission: DELETE /permissions/:id
func (h *Controller) DeletePermission(c *gin.Context) {
	id, err := response.ParseID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeletePermission(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	middleware.SetAudit(c, "permissions", id, nil, nil)
	response.OK(c, "Permission berhasil dihapus", nil)
}

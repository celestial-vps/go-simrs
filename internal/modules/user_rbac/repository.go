package user_rbac

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository adalah akses data modul user_rbac.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	// User
	ListUsers(ctx context.Context, q ListUsersQuery) ([]User, int64, error)
	GetUser(ctx context.Context, id int64, lock bool) (*User, error)
	CreateUser(ctx context.Context, u *User) error
	UpdateUser(ctx context.Context, id int64, fields map[string]any) error
	SoftDeleteUser(ctx context.Context, id int64) error
	UsernameExists(ctx context.Context, username string, exceptID int64) (bool, error)
	EmailExists(ctx context.Context, email string, exceptID int64) (bool, error)
	CountActiveUsersInRole(ctx context.Context, roleID int64, exceptUserID int64) (int64, error)
	UserIDsByRole(ctx context.Context, roleID int64) ([]int64, error)
	GetOverrides(ctx context.Context, userID int64) ([]UserPermissionOverride, error)
	ReplaceOverrides(ctx context.Context, userID int64, items []UserPermissionOverride) error
	EffectivePermissions(ctx context.Context, userID, roleID int64) ([]string, error)

	// Role
	ListRoles(ctx context.Context, q ListRolesQuery) ([]Role, int64, error)
	GetRole(ctx context.Context, id int64, lock bool) (*Role, error)
	RoleCodeExists(ctx context.Context, code string, exceptID int64) (bool, error)
	CreateRole(ctx context.Context, r *Role) error
	UpdateRole(ctx context.Context, id int64, fields map[string]any) error
	SoftDeleteRole(ctx context.Context, id int64) error
	CountUsersInRole(ctx context.Context, roleID int64) (int64, error)
	RoleCounts(ctx context.Context, roleIDs []int64) (users map[int64]int64, perms map[int64]int64, err error)
	RolePermissionIDs(ctx context.Context, roleID int64) ([]int64, error)
	ReplaceRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64) error
	CountPermissionsByIDs(ctx context.Context, ids []int64) (int64, error)

	// Permission
	ListPermissions(ctx context.Context, q ListPermissionsQuery) ([]Permission, int64, error)
	ListAllPermissions(ctx context.Context) ([]Permission, error)
	GetPermission(ctx context.Context, id int64) (*Permission, error)
	PermissionCodeExists(ctx context.Context, code string) (bool, error)
	CreatePermission(ctx context.Context, p *Permission) error
	UpdatePermission(ctx context.Context, id int64, fields map[string]any) error
	DeletePermission(ctx context.Context, id int64) error
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	return strings.ReplaceAll(s, `_`, `\_`)
}

func orderClause(sortBy, dir string, allowed map[string]string, fallback string) string {
	col, ok := allowed[sortBy]
	if !ok {
		return fallback
	}
	if strings.EqualFold(dir, "desc") {
		return col + " DESC"
	}
	return col + " ASC"
}

// ---------------------------------------------------------------- User

var userSort = map[string]string{
	"username": "users.username", "full_name": "users.full_name", "email": "users.email",
	"created_at": "users.created_at", "last_login_at": "users.last_login_at", "is_active": "users.is_active",
}

func (r *repository) ListUsers(ctx context.Context, q ListUsersQuery) ([]User, int64, error) {
	tx := r.db.WithContext(ctx).Model(&User{})
	if q.Search != "" {
		like := "%" + escapeLike(strings.ToLower(q.Search)) + "%"
		tx = tx.Where(`lower(users.username) LIKE ? OR lower(users.full_name) LIKE ? OR lower(coalesce(users.email,'')) LIKE ?`, like, like, like)
	}
	if q.RoleID > 0 {
		tx = tx.Where("users.role_id = ?", q.RoleID)
	}
	if q.IsActive != nil {
		tx = tx.Where("users.is_active = ?", *q.IsActive)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []User
	err := tx.Preload("Role").
		Order(orderClause(q.SortBy, q.SortDir, userSort, "users.created_at DESC")).
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&users).Error
	return users, total, err
}

func (r *repository) GetUser(ctx context.Context, id int64, lock bool) (*User, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var u User
	if err := tx.First(&u, id).Error; err != nil {
		return nil, err
	}
	var role Role
	if err := r.db.WithContext(ctx).First(&role, u.RoleID).Error; err == nil {
		u.Role = &role
	}
	return &u, nil
}

func (r *repository) CreateUser(ctx context.Context, u *User) error {
	return r.db.WithContext(ctx).Omit("Role").Create(u).Error
}

func (r *repository) UpdateUser(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) SoftDeleteUser(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&User{}, id).Error
}

func (r *repository) UsernameExists(ctx context.Context, username string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&User{}).
		Where("lower(username) = lower(?) AND id <> ?", username, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) EmailExists(ctx context.Context, email string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&User{}).
		Where("lower(email) = lower(?) AND id <> ?", email, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CountActiveUsersInRole(ctx context.Context, roleID int64, exceptUserID int64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&User{}).
		Where("role_id = ? AND is_active = TRUE AND id <> ?", roleID, exceptUserID).Count(&n).Error
	return n, err
}

func (r *repository) UserIDsByRole(ctx context.Context, roleID int64) ([]int64, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Model(&User{}).Where("role_id = ?", roleID).Pluck("id", &ids).Error
	return ids, err
}

func (r *repository) GetOverrides(ctx context.Context, userID int64) ([]UserPermissionOverride, error) {
	var items []UserPermissionOverride
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&items).Error
	return items, err
}

func (r *repository) ReplaceOverrides(ctx context.Context, userID int64, items []UserPermissionOverride) error {
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&UserPermissionOverride{}).Error; err != nil {
		return err
	}
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&items).Error
}

func (r *repository) EffectivePermissions(ctx context.Context, userID, roleID int64) ([]string, error) {
	var codes []string
	err := r.db.WithContext(ctx).Raw(`
		SELECT code FROM (
			SELECT p.code FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id
			WHERE rp.role_id = ?
			  AND NOT EXISTS (SELECT 1 FROM user_permission_overrides o WHERE o.user_id = ? AND o.permission_id = p.id AND o.is_granted = FALSE)
			UNION
			SELECT p.code FROM user_permission_overrides o JOIN permissions p ON p.id = o.permission_id
			WHERE o.user_id = ? AND o.is_granted = TRUE
		) x ORDER BY code`, roleID, userID, userID).Scan(&codes).Error
	return codes, err
}

// ---------------------------------------------------------------- Role

var roleSort = map[string]string{"code": "roles.code", "name": "roles.name", "created_at": "roles.created_at", "is_active": "roles.is_active"}

func (r *repository) ListRoles(ctx context.Context, q ListRolesQuery) ([]Role, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Role{})
	if q.Search != "" {
		like := "%" + escapeLike(strings.ToLower(q.Search)) + "%"
		tx = tx.Where("lower(roles.code) LIKE ? OR lower(roles.name) LIKE ?", like, like)
	}
	if q.IsActive != nil {
		tx = tx.Where("roles.is_active = ?", *q.IsActive)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var roles []Role
	err := tx.Order(orderClause(q.SortBy, q.SortDir, roleSort, "roles.name ASC")).
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&roles).Error
	return roles, total, err
}

func (r *repository) GetRole(ctx context.Context, id int64, lock bool) (*Role, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var role Role
	if err := tx.First(&role, id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *repository) RoleCodeExists(ctx context.Context, code string, exceptID int64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Role{}).Where("code = ? AND id <> ?", code, exceptID).Count(&n).Error
	return n > 0, err
}

func (r *repository) CreateRole(ctx context.Context, role *Role) error {
	return r.db.WithContext(ctx).Omit("Permissions").Create(role).Error
}

func (r *repository) UpdateRole(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&Role{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) SoftDeleteRole(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Role{}, id).Error
}

func (r *repository) CountUsersInRole(ctx context.Context, roleID int64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&User{}).Where("role_id = ?", roleID).Count(&n).Error
	return n, err
}

func (r *repository) RoleCounts(ctx context.Context, roleIDs []int64) (map[int64]int64, map[int64]int64, error) {
	users := map[int64]int64{}
	perms := map[int64]int64{}
	if len(roleIDs) == 0 {
		return users, perms, nil
	}
	type row struct {
		RoleID int64
		N      int64
	}
	var ur, pr []row
	if err := r.db.WithContext(ctx).Model(&User{}).Select("role_id, count(*) AS n").
		Where("role_id IN ?", roleIDs).Group("role_id").Scan(&ur).Error; err != nil {
		return nil, nil, err
	}
	if err := r.db.WithContext(ctx).Model(&RolePermission{}).Select("role_id, count(*) AS n").
		Where("role_id IN ?", roleIDs).Group("role_id").Scan(&pr).Error; err != nil {
		return nil, nil, err
	}
	for _, x := range ur {
		users[x.RoleID] = x.N
	}
	for _, x := range pr {
		perms[x.RoleID] = x.N
	}
	return users, perms, nil
}

func (r *repository) RolePermissionIDs(ctx context.Context, roleID int64) ([]int64, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Model(&RolePermission{}).Where("role_id = ?", roleID).Order("permission_id").Pluck("permission_id", &ids).Error
	return ids, err
}

func (r *repository) ReplaceRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64) error {
	if err := r.db.WithContext(ctx).Where("role_id = ?", roleID).Delete(&RolePermission{}).Error; err != nil {
		return err
	}
	if len(permissionIDs) == 0 {
		return nil
	}
	rows := make([]RolePermission, 0, len(permissionIDs))
	for _, id := range permissionIDs {
		rows = append(rows, RolePermission{RoleID: roleID, PermissionID: id})
	}
	return r.db.WithContext(ctx).Create(&rows).Error
}

func (r *repository) CountPermissionsByIDs(ctx context.Context, ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var n int64
	err := r.db.WithContext(ctx).Model(&Permission{}).Where("id IN ?", ids).Count(&n).Error
	return n, err
}

// ---------------------------------------------------------------- Permission

var permissionSort = map[string]string{"code": "permissions.code", "module": "permissions.module", "action": "permissions.action"}

func (r *repository) ListPermissions(ctx context.Context, q ListPermissionsQuery) ([]Permission, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Permission{})
	if q.Search != "" {
		like := "%" + escapeLike(strings.ToLower(q.Search)) + "%"
		tx = tx.Where("lower(permissions.code) LIKE ? OR lower(coalesce(permissions.description,'')) LIKE ?", like, like)
	}
	if q.Module != "" {
		tx = tx.Where("permissions.module = ?", q.Module)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []Permission
	err := tx.Order(orderClause(q.SortBy, q.SortDir, permissionSort, "permissions.module ASC, permissions.code ASC")).
		Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&items).Error
	return items, total, err
}

func (r *repository) ListAllPermissions(ctx context.Context) ([]Permission, error) {
	var items []Permission
	err := r.db.WithContext(ctx).Order("module, code").Find(&items).Error
	return items, err
}

func (r *repository) GetPermission(ctx context.Context, id int64) (*Permission, error) {
	var p Permission
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) PermissionCodeExists(ctx context.Context, code string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Permission{}).Where("code = ?", code).Count(&n).Error
	return n > 0, err
}

func (r *repository) CreatePermission(ctx context.Context, p *Permission) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *repository) UpdatePermission(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&Permission{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) DeletePermission(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Permission{}, id).Error
}

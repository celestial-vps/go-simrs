package user_rbac

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/internal/modules/auth"
	"github.com/rs-simrs/go-simrs/pkg/jwt"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

const (
	superAdminRole = "SUPERADMIN"
	bcryptCost     = 10
)

var permissionCodeRe = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)
var roleCodeRe = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,49}$`)

// Actor adalah user yang melakukan aksi (dari konteks request).
type Actor struct {
	UserID      int64
	RoleCode    string
	Permissions map[string]struct{}
}

func (a Actor) isSuperAdmin() bool { return a.RoleCode == superAdminRole }

// SessionManager adalah bagian SessionStore yang dibutuhkan modul ini (mudah di-mock).
type SessionManager interface {
	DeleteAllForUser(ctx context.Context, userID int64) (int, error)
	UpdatePermissions(ctx context.Context, userID int64, roleID int64, roleCode string, perms []string) error
	ListForUser(ctx context.Context, userID int64) ([]jwt.Session, error)
	Delete(ctx context.Context, userID int64, sessionID string) error
}

// Service adalah logika bisnis manajemen user, role, dan permission.
type Service interface {
	ListUsers(ctx context.Context, q ListUsersQuery) ([]UserResponse, int64, error)
	GetUser(ctx context.Context, id int64) (*UserResponse, error)
	CreateUser(ctx context.Context, actor Actor, req CreateUserRequest) (*UserResponse, error)
	UpdateUser(ctx context.Context, actor Actor, id int64, req UpdateUserRequest) (*UserResponse, error)
	DeleteUser(ctx context.Context, actor Actor, id int64) error
	SetUserStatus(ctx context.Context, actor Actor, id int64, active bool) (*UserResponse, error)
	ResetPassword(ctx context.Context, actor Actor, id int64, req ResetPasswordRequest) (*ResetPasswordResponse, error)
	GetPermissionOverrides(ctx context.Context, id int64) ([]PermissionOverrideItem, error)
	SetPermissionOverrides(ctx context.Context, actor Actor, id int64, req SetPermissionOverridesRequest) error
	ListSessions(ctx context.Context, id int64) ([]SessionResponse, error)
	RevokeSessions(ctx context.Context, id int64) (int, error)

	ListRoles(ctx context.Context, q ListRolesQuery) ([]RoleResponse, int64, error)
	GetRole(ctx context.Context, id int64) (*RoleResponse, error)
	CreateRole(ctx context.Context, actor Actor, req CreateRoleRequest) (*RoleResponse, error)
	UpdateRole(ctx context.Context, actor Actor, id int64, req UpdateRoleRequest) (*RoleResponse, error)
	DeleteRole(ctx context.Context, actor Actor, id int64) error
	SetRolePermissions(ctx context.Context, actor Actor, id int64, req SetRolePermissionsRequest) (*RoleResponse, error)

	ListPermissions(ctx context.Context, q ListPermissionsQuery) ([]PermissionResponse, int64, error)
	GroupedPermissions(ctx context.Context) ([]PermissionGroup, error)
	CreatePermission(ctx context.Context, req CreatePermissionRequest) (*PermissionResponse, error)
	UpdatePermission(ctx context.Context, id int64, req UpdatePermissionRequest) (*PermissionResponse, error)
	DeletePermission(ctx context.Context, id int64) error
}

type service struct {
	db       *gorm.DB
	repo     Repository
	sessions SessionManager
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository, sessions SessionManager) Service {
	return &service{db: db, repo: repo, sessions: sessions}
}

// ================================================================ User

func (s *service) ListUsers(ctx context.Context, q ListUsersQuery) ([]UserResponse, int64, error) {
	users, total, err := s.repo.ListUsers(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]UserResponse, 0, len(users))
	for i := range users {
		out = append(out, toUserResponse(&users[i]))
	}
	return out, total, nil
}

func (s *service) GetUser(ctx context.Context, id int64) (*UserResponse, error) {
	u, err := s.repo.GetUser(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	r := toUserResponse(u)
	return &r, nil
}

func (s *service) CreateUser(ctx context.Context, actor Actor, req CreateUserRequest) (*UserResponse, error) {
	req.Username = strings.TrimSpace(req.Username)
	if err := auth.ValidatePasswordPolicy(req.Password); err != nil {
		return nil, response.Unprocessable(err.Error(), map[string]string{"password": err.Error()})
	}
	if dup, err := s.repo.UsernameExists(ctx, req.Username, 0); err != nil {
		return nil, err
	} else if dup {
		return nil, response.Unprocessable("Username sudah dipakai", map[string]string{"username": "Username sudah dipakai"})
	}
	if req.Email != nil && *req.Email != "" {
		if dup, err := s.repo.EmailExists(ctx, *req.Email, 0); err != nil {
			return nil, err
		} else if dup {
			return nil, response.Unprocessable("Email sudah dipakai", map[string]string{"email": "Email sudah dipakai"})
		}
	}
	role, err := s.repo.GetRole(ctx, req.RoleID, false)
	if err != nil {
		return nil, response.Unprocessable("Role tidak ditemukan", map[string]string{"role_id": "Role tidak ditemukan"})
	}
	if role.Code == superAdminRole && !actor.isSuperAdmin() {
		return nil, response.ErrForbidden
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return nil, err
	}
	u := &User{
		Username: req.Username, Email: blankToNil(req.Email), PasswordHash: string(hash), FullName: strings.TrimSpace(req.FullName),
		RoleID: req.RoleID, EmployeeID: req.EmployeeID, Phone: blankToNil(req.Phone),
		IsActive: boolOr(req.IsActive, true), MustChangePassword: boolOr(req.MustChangePassword, true),
	}
	if err := s.repo.CreateUser(ctx, u); err != nil {
		return nil, err
	}
	u.Role = role
	r := toUserResponse(u)
	return &r, nil
}

func (s *service) UpdateUser(ctx context.Context, actor Actor, id int64, req UpdateUserRequest) (*UserResponse, error) {
	var result *UserResponse
	var roleChanged bool
	var finalRole *Role
	var deactivated bool

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		u, err := repo.GetUser(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if u.Role != nil && u.Role.Code == superAdminRole && !actor.isSuperAdmin() {
			return response.ErrForbidden
		}

		fields := map[string]any{}
		if req.FullName != nil {
			fields["full_name"] = strings.TrimSpace(*req.FullName)
		}
		if req.Email != nil {
			email := strings.TrimSpace(*req.Email)
			if email != "" {
				if dup, err := repo.EmailExists(ctx, email, id); err != nil {
					return err
				} else if dup {
					return response.Unprocessable("Email sudah dipakai", map[string]string{"email": "Email sudah dipakai"})
				}
				fields["email"] = email
			} else {
				fields["email"] = nil
			}
		}
		if req.Phone != nil {
			fields["phone"] = blankToNil(req.Phone)
		}
		if req.EmployeeID != nil {
			fields["employee_id"] = *req.EmployeeID
		}
		if req.MustChangePassword != nil {
			fields["must_change_password"] = *req.MustChangePassword
		}

		finalRole = u.Role
		if req.RoleID != nil && *req.RoleID != u.RoleID {
			role, err := repo.GetRole(ctx, *req.RoleID, false)
			if err != nil {
				return response.Unprocessable("Role tidak ditemukan", map[string]string{"role_id": "Role tidak ditemukan"})
			}
			if role.Code == superAdminRole && !actor.isSuperAdmin() {
				return response.ErrForbidden
			}
			if u.Role != nil && u.Role.Code == superAdminRole {
				if err := ensureAnotherSuperAdmin(ctx, repo, u.Role.ID, id); err != nil {
					return err
				}
			}
			fields["role_id"] = role.ID
			finalRole = role
			roleChanged = true
		}
		if req.IsActive != nil && *req.IsActive != u.IsActive {
			if !*req.IsActive {
				if id == actor.UserID {
					return response.BadRequest("Anda tidak dapat menonaktifkan akun sendiri")
				}
				if u.Role != nil && u.Role.Code == superAdminRole {
					if err := ensureAnotherSuperAdmin(ctx, repo, u.Role.ID, id); err != nil {
						return err
					}
				}
				deactivated = true
			}
			fields["is_active"] = *req.IsActive
			if *req.IsActive {
				fields["failed_login_count"] = 0
				fields["locked_until"] = nil
			}
		}
		if err := repo.UpdateUser(ctx, id, fields); err != nil {
			return err
		}
		updated, err := repo.GetUser(ctx, id, false)
		if err != nil {
			return err
		}
		r := toUserResponse(updated)
		result = &r
		return nil
	})
	if err != nil {
		return nil, err
	}

	switch {
	case deactivated:
		s.revoke(ctx, id)
	case roleChanged && finalRole != nil:
		s.syncSessions(ctx, id, finalRole.ID, finalRole.Code)
	}
	return result, nil
}

func (s *service) DeleteUser(ctx context.Context, actor Actor, id int64) error {
	if id == actor.UserID {
		return response.BadRequest("Anda tidak dapat menghapus akun sendiri")
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		u, err := repo.GetUser(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if u.Role != nil && u.Role.Code == superAdminRole {
			if !actor.isSuperAdmin() {
				return response.ErrForbidden
			}
			if err := ensureAnotherSuperAdmin(ctx, repo, u.Role.ID, id); err != nil {
				return err
			}
		}
		return repo.SoftDeleteUser(ctx, id)
	})
	if err != nil {
		return err
	}
	s.revoke(ctx, id)
	return nil
}

func (s *service) SetUserStatus(ctx context.Context, actor Actor, id int64, active bool) (*UserResponse, error) {
	return s.UpdateUser(ctx, actor, id, UpdateUserRequest{IsActive: &active})
}

func (s *service) ResetPassword(ctx context.Context, actor Actor, id int64, req ResetPasswordRequest) (*ResetPasswordResponse, error) {
	u, err := s.repo.GetUser(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if u.Role != nil && u.Role.Code == superAdminRole && !actor.isSuperAdmin() {
		return nil, response.ErrForbidden
	}
	var password string
	if req.NewPassword != nil && *req.NewPassword != "" {
		password = *req.NewPassword
		if err := auth.ValidatePasswordPolicy(password); err != nil {
			return nil, response.Unprocessable(err.Error(), map[string]string{"new_password": err.Error()})
		}
	} else {
		password, err = randomPassword(12)
		if err != nil {
			return nil, err
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateUser(ctx, id, map[string]any{
		"password_hash": string(hash), "must_change_password": true, "failed_login_count": 0, "locked_until": nil,
	}); err != nil {
		return nil, err
	}
	s.revoke(ctx, id)
	return &ResetPasswordResponse{TemporaryPassword: password}, nil
}

func (s *service) GetPermissionOverrides(ctx context.Context, id int64) ([]PermissionOverrideItem, error) {
	if _, err := s.repo.GetUser(ctx, id, false); err != nil {
		return nil, notFoundOr(err)
	}
	items, err := s.repo.GetOverrides(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]PermissionOverrideItem, 0, len(items))
	for _, it := range items {
		out = append(out, PermissionOverrideItem{PermissionID: it.PermissionID, IsGranted: it.IsGranted})
	}
	return out, nil
}

func (s *service) SetPermissionOverrides(ctx context.Context, actor Actor, id int64, req SetPermissionOverridesRequest) error {
	var roleID int64
	var roleCode string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		u, err := repo.GetUser(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if u.Role != nil {
			roleID, roleCode = u.Role.ID, u.Role.Code
			if u.Role.Code == superAdminRole && !actor.isSuperAdmin() {
				return response.ErrForbidden
			}
		}
		ids := make([]int64, 0, len(req.Overrides))
		seen := map[int64]struct{}{}
		items := make([]UserPermissionOverride, 0, len(req.Overrides))
		for _, o := range req.Overrides {
			if _, dup := seen[o.PermissionID]; dup {
				return response.BadRequest("Permission duplikat pada daftar override")
			}
			seen[o.PermissionID] = struct{}{}
			ids = append(ids, o.PermissionID)
			items = append(items, UserPermissionOverride{UserID: id, PermissionID: o.PermissionID, IsGranted: o.IsGranted})
		}
		n, err := repo.CountPermissionsByIDs(ctx, ids)
		if err != nil {
			return err
		}
		if int(n) != len(ids) {
			return response.BadRequest("Terdapat permission yang tidak ditemukan")
		}
		if !actor.isSuperAdmin() {
			if err := s.assertActorHolds(ctx, repo, actor, grantedIDs(items)); err != nil {
				return err
			}
		}
		return repo.ReplaceOverrides(ctx, id, items)
	})
	if err != nil {
		return err
	}
	s.syncSessions(ctx, id, roleID, roleCode)
	return nil
}

func (s *service) ListSessions(ctx context.Context, id int64) ([]SessionResponse, error) {
	if _, err := s.repo.GetUser(ctx, id, false); err != nil {
		return nil, notFoundOr(err)
	}
	sessions, err := s.sessions.ListForUser(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]SessionResponse, 0, len(sessions))
	for _, sess := range sessions {
		out = append(out, SessionResponse{SessionID: sess.SessionID, IP: sess.IP, UserAgent: sess.UserAgent, CreatedAt: sess.CreatedAt})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *service) RevokeSessions(ctx context.Context, id int64) (int, error) {
	if _, err := s.repo.GetUser(ctx, id, false); err != nil {
		return 0, notFoundOr(err)
	}
	return s.sessions.DeleteAllForUser(ctx, id)
}

// ================================================================ Role

func (s *service) ListRoles(ctx context.Context, q ListRolesQuery) ([]RoleResponse, int64, error) {
	roles, total, err := s.repo.ListRoles(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	ids := make([]int64, 0, len(roles))
	for _, r := range roles {
		ids = append(ids, r.ID)
	}
	users, perms, err := s.repo.RoleCounts(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	out := make([]RoleResponse, 0, len(roles))
	for i := range roles {
		r := toRoleResponse(&roles[i])
		r.UserCount = users[roles[i].ID]
		r.PermissionCount = perms[roles[i].ID]
		out = append(out, r)
	}
	return out, total, nil
}

func (s *service) GetRole(ctx context.Context, id int64) (*RoleResponse, error) {
	role, err := s.repo.GetRole(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	return s.roleDetail(ctx, role)
}

func (s *service) roleDetail(ctx context.Context, role *Role) (*RoleResponse, error) {
	permIDs, err := s.repo.RolePermissionIDs(ctx, role.ID)
	if err != nil {
		return nil, err
	}
	users, perms, err := s.repo.RoleCounts(ctx, []int64{role.ID})
	if err != nil {
		return nil, err
	}
	r := toRoleResponse(role)
	r.PermissionIDs = permIDs
	r.UserCount = users[role.ID]
	r.PermissionCount = perms[role.ID]
	return &r, nil
}

func (s *service) CreateRole(ctx context.Context, actor Actor, req CreateRoleRequest) (*RoleResponse, error) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if !roleCodeRe.MatchString(req.Code) {
		return nil, response.Unprocessable("Kode role tidak valid", map[string]string{"code": "Huruf besar, angka, dan underscore; diawali huruf"})
	}
	if req.Code == superAdminRole {
		return nil, response.ErrForbidden
	}
	var created *Role
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if dup, err := repo.RoleCodeExists(ctx, req.Code, 0); err != nil {
			return err
		} else if dup {
			return response.Unprocessable("Kode role sudah dipakai", map[string]string{"code": "Kode role sudah dipakai"})
		}
		role := &Role{Code: req.Code, Name: strings.TrimSpace(req.Name), Description: blankToNil(req.Description), IsActive: boolOr(req.IsActive, true)}
		if err := repo.CreateRole(ctx, role); err != nil {
			return err
		}
		if len(req.PermissionIDs) > 0 {
			ids, err := s.validatePermissionIDs(ctx, repo, actor, req.PermissionIDs)
			if err != nil {
				return err
			}
			if err := repo.ReplaceRolePermissions(ctx, role.ID, ids); err != nil {
				return err
			}
		}
		created = role
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.roleDetail(ctx, created)
}

func (s *service) UpdateRole(ctx context.Context, actor Actor, id int64, req UpdateRoleRequest) (*RoleResponse, error) {
	var role *Role
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		r, err := repo.GetRole(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if r.Code == superAdminRole && !actor.isSuperAdmin() {
			return response.ErrForbidden
		}
		fields := map[string]any{}
		if req.Name != nil {
			fields["name"] = strings.TrimSpace(*req.Name)
		}
		if req.Description != nil {
			fields["description"] = blankToNil(req.Description)
		}
		if req.IsActive != nil {
			if !*req.IsActive && r.Code == superAdminRole {
				return response.BadRequest("Role SUPERADMIN tidak dapat dinonaktifkan")
			}
			fields["is_active"] = *req.IsActive
		}
		if err := repo.UpdateRole(ctx, id, fields); err != nil {
			return err
		}
		role, err = repo.GetRole(ctx, id, false)
		return err
	})
	if err != nil {
		return nil, err
	}
	if req.IsActive != nil && !*req.IsActive {
		s.revokeRole(ctx, id)
	}
	return s.roleDetail(ctx, role)
}

func (s *service) DeleteRole(ctx context.Context, actor Actor, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		role, err := repo.GetRole(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if role.IsSystem {
			return response.BadRequest("Role bawaan sistem tidak dapat dihapus")
		}
		n, err := repo.CountUsersInRole(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return response.Conflict(fmt.Sprintf("Role masih dipakai %d user", n))
		}
		if err := repo.ReplaceRolePermissions(ctx, id, nil); err != nil {
			return err
		}
		return repo.SoftDeleteRole(ctx, id)
	})
}

func (s *service) SetRolePermissions(ctx context.Context, actor Actor, id int64, req SetRolePermissionsRequest) (*RoleResponse, error) {
	var role *Role
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		r, err := repo.GetRole(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if r.Code == superAdminRole {
			return response.BadRequest("Permission role SUPERADMIN tidak dapat diubah")
		}
		ids, err := s.validatePermissionIDs(ctx, repo, actor, req.PermissionIDs)
		if err != nil {
			return err
		}
		if err := repo.ReplaceRolePermissions(ctx, id, ids); err != nil {
			return err
		}
		role = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Terapkan perubahan ke sesi aktif seluruh user di role ini.
	userIDs, err := s.repo.UserIDsByRole(ctx, id)
	if err == nil {
		for _, uid := range userIDs {
			s.syncSessions(ctx, uid, role.ID, role.Code)
		}
	}
	return s.roleDetail(ctx, role)
}

// validatePermissionIDs memastikan semua id valid, tanpa duplikat, dan non-superadmin
// hanya boleh memberikan permission yang ia miliki sendiri (mencegah eskalasi hak akses).
func (s *service) validatePermissionIDs(ctx context.Context, repo Repository, actor Actor, ids []int64) ([]int64, error) {
	uniq := make([]int64, 0, len(ids))
	seen := map[int64]struct{}{}
	for _, id := range ids {
		if id <= 0 {
			return nil, response.BadRequest("ID permission tidak valid")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	n, err := repo.CountPermissionsByIDs(ctx, uniq)
	if err != nil {
		return nil, err
	}
	if int(n) != len(uniq) {
		return nil, response.BadRequest("Terdapat permission yang tidak ditemukan")
	}
	if !actor.isSuperAdmin() {
		if err := s.assertActorHolds(ctx, repo, actor, uniq); err != nil {
			return nil, err
		}
	}
	return uniq, nil
}

func (s *service) assertActorHolds(ctx context.Context, repo Repository, actor Actor, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	all, err := repo.ListAllPermissions(ctx)
	if err != nil {
		return err
	}
	byID := make(map[int64]string, len(all))
	for _, p := range all {
		byID[p.ID] = p.Code
	}
	for _, id := range ids {
		code := byID[id]
		if _, ok := actor.Permissions[code]; !ok {
			return response.NewError(http.StatusForbidden, "Anda tidak dapat memberikan permission yang tidak Anda miliki: "+code)
		}
	}
	return nil
}

// ================================================================ Permission

func (s *service) ListPermissions(ctx context.Context, q ListPermissionsQuery) ([]PermissionResponse, int64, error) {
	items, total, err := s.repo.ListPermissions(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]PermissionResponse, 0, len(items))
	for _, p := range items {
		out = append(out, toPermissionResponse(p))
	}
	return out, total, nil
}

func (s *service) GroupedPermissions(ctx context.Context) ([]PermissionGroup, error) {
	items, err := s.repo.ListAllPermissions(ctx)
	if err != nil {
		return nil, err
	}
	var groups []PermissionGroup
	idx := map[string]int{}
	for _, p := range items {
		i, ok := idx[p.Module]
		if !ok {
			i = len(groups)
			idx[p.Module] = i
			groups = append(groups, PermissionGroup{Module: p.Module})
		}
		groups[i].Permissions = append(groups[i].Permissions, toPermissionResponse(p))
	}
	if groups == nil {
		groups = []PermissionGroup{}
	}
	return groups, nil
}

func (s *service) CreatePermission(ctx context.Context, req CreatePermissionRequest) (*PermissionResponse, error) {
	code := strings.ToLower(strings.TrimSpace(req.Code))
	if !permissionCodeRe.MatchString(code) {
		return nil, response.Unprocessable("Format code harus modul.aksi (huruf kecil, angka, underscore)", map[string]string{"code": "Format harus modul.aksi"})
	}
	if dup, err := s.repo.PermissionCodeExists(ctx, code); err != nil {
		return nil, err
	} else if dup {
		return nil, response.Unprocessable("Permission sudah ada", map[string]string{"code": "Permission sudah ada"})
	}
	parts := strings.SplitN(code, ".", 2)
	p := &Permission{Code: code, Module: parts[0], Action: parts[1], Description: blankToNil(req.Description)}
	if err := s.repo.CreatePermission(ctx, p); err != nil {
		return nil, err
	}
	r := toPermissionResponse(*p)
	return &r, nil
}

func (s *service) UpdatePermission(ctx context.Context, id int64, req UpdatePermissionRequest) (*PermissionResponse, error) {
	if _, err := s.repo.GetPermission(ctx, id); err != nil {
		return nil, notFoundOr(err)
	}
	if err := s.repo.UpdatePermission(ctx, id, map[string]any{"description": blankToNil(req.Description)}); err != nil {
		return nil, err
	}
	p, err := s.repo.GetPermission(ctx, id)
	if err != nil {
		return nil, err
	}
	r := toPermissionResponse(*p)
	return &r, nil
}

func (s *service) DeletePermission(ctx context.Context, id int64) error {
	if _, err := s.repo.GetPermission(ctx, id); err != nil {
		return notFoundOr(err)
	}
	return s.repo.DeletePermission(ctx, id)
}

// ================================================================ helper

func ensureAnotherSuperAdmin(ctx context.Context, repo Repository, superRoleID, exceptUserID int64) error {
	n, err := repo.CountActiveUsersInRole(ctx, superRoleID, exceptUserID)
	if err != nil {
		return err
	}
	if n == 0 {
		return response.BadRequest("Minimal harus ada satu SUPERADMIN aktif")
	}
	return nil
}

// syncSessions menghitung ulang permission efektif dan menulisnya ke semua sesi aktif user.
func (s *service) syncSessions(ctx context.Context, userID, roleID int64, roleCode string) {
	perms, err := s.repo.EffectivePermissions(ctx, userID, roleID)
	if err != nil {
		log.Printf("user_rbac: gagal menghitung permission user %d: %v", userID, err)
		return
	}
	if err := s.sessions.UpdatePermissions(context.WithoutCancel(ctx), userID, roleID, roleCode, perms); err != nil {
		log.Printf("user_rbac: gagal menyinkronkan sesi user %d: %v", userID, err)
	}
}

func (s *service) revoke(ctx context.Context, userID int64) {
	if _, err := s.sessions.DeleteAllForUser(context.WithoutCancel(ctx), userID); err != nil {
		log.Printf("user_rbac: gagal mencabut sesi user %d: %v", userID, err)
	}
}

func (s *service) revokeRole(ctx context.Context, roleID int64) {
	ids, err := s.repo.UserIDsByRole(ctx, roleID)
	if err != nil {
		return
	}
	for _, id := range ids {
		s.revoke(ctx, id)
	}
}

func grantedIDs(items []UserPermissionOverride) []int64 {
	var ids []int64
	for _, it := range items {
		if it.IsGranted {
			ids = append(ids, it.PermissionID)
		}
	}
	return ids
}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

func blankToNil(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func boolOr(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}

func toUserResponse(u *User) UserResponse {
	r := UserResponse{
		ID: u.ID, Username: u.Username, Email: u.Email, FullName: u.FullName, Phone: u.Phone, EmployeeID: u.EmployeeID,
		IsActive: u.IsActive, MustChangePassword: u.MustChangePassword, LockedUntil: u.LockedUntil,
		LastLoginAt: u.LastLoginAt, LastLoginIP: u.LastLoginIP, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
	if u.Role != nil {
		r.Role = &RoleBrief{ID: u.Role.ID, Code: u.Role.Code, Name: u.Role.Name}
	}
	return r
}

func toRoleResponse(r *Role) RoleResponse {
	return RoleResponse{ID: r.ID, Code: r.Code, Name: r.Name, Description: r.Description, IsSystem: r.IsSystem, IsActive: r.IsActive, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

func toPermissionResponse(p Permission) PermissionResponse {
	return PermissionResponse{ID: p.ID, Code: p.Code, Module: p.Module, Action: p.Action, Description: p.Description}
}

const passwordChars = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"

// randomPassword membuat password acak yang lolos kebijakan (huruf besar, kecil, angka).
func randomPassword(n int) (string, error) {
	for {
		b := make([]byte, n)
		for i := range b {
			idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(passwordChars))))
			if err != nil {
				return "", err
			}
			b[i] = passwordChars[idx.Int64()]
		}
		if auth.ValidatePasswordPolicy(string(b)) == nil {
			return string(b), nil
		}
	}
}

package user_rbac

import "time"

// ---------- User ----------

// ListUsersQuery adalah filter daftar user (query string).
type ListUsersQuery struct {
	Search   string
	RoleID   int64
	IsActive *bool
	Page     int
	PerPage  int
	SortBy   string
	SortDir  string
}

// CreateUserRequest adalah payload POST /users.
type CreateUserRequest struct {
	Username           string  `json:"username" binding:"required,min=3,max=60"`
	Email              *string `json:"email" binding:"omitempty,email,max=150"`
	Password           string  `json:"password" binding:"required,min=8,max=128"`
	FullName           string  `json:"full_name" binding:"required,min=2,max=150"`
	RoleID             int64   `json:"role_id" binding:"required,gt=0"`
	EmployeeID         *int64  `json:"employee_id"`
	Phone              *string `json:"phone" binding:"omitempty,max=30"`
	IsActive           *bool   `json:"is_active"`
	MustChangePassword *bool   `json:"must_change_password"`
}

// UpdateUserRequest adalah payload PUT /users/:id (semua field opsional).
type UpdateUserRequest struct {
	Email              *string `json:"email" binding:"omitempty,email,max=150"`
	FullName           *string `json:"full_name" binding:"omitempty,min=2,max=150"`
	RoleID             *int64  `json:"role_id" binding:"omitempty,gt=0"`
	EmployeeID         *int64  `json:"employee_id"`
	Phone              *string `json:"phone" binding:"omitempty,max=30"`
	IsActive           *bool   `json:"is_active"`
	MustChangePassword *bool   `json:"must_change_password"`
}

// ResetPasswordRequest: kosongkan new_password untuk membuat password sementara otomatis.
type ResetPasswordRequest struct {
	NewPassword *string `json:"new_password" binding:"omitempty,min=8,max=128"`
}

// SetStatusRequest adalah payload PATCH /users/:id/status.
type SetStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// PermissionOverrideItem adalah satu override permission per user.
type PermissionOverrideItem struct {
	PermissionID int64 `json:"permission_id" binding:"required,gt=0"`
	IsGranted    bool  `json:"is_granted"`
}

// SetPermissionOverridesRequest mengganti seluruh override user.
type SetPermissionOverridesRequest struct {
	Overrides []PermissionOverrideItem `json:"overrides" binding:"dive"`
}

// RoleBrief ringkasan role dalam respons user.
type RoleBrief struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// UserResponse adalah representasi user (tanpa hash password).
type UserResponse struct {
	ID                 int64      `json:"id"`
	Username           string     `json:"username"`
	Email              *string    `json:"email"`
	FullName           string     `json:"full_name"`
	Phone              *string    `json:"phone"`
	EmployeeID         *int64     `json:"employee_id"`
	Role               *RoleBrief `json:"role"`
	IsActive           bool       `json:"is_active"`
	MustChangePassword bool       `json:"must_change_password"`
	LockedUntil        *time.Time `json:"locked_until"`
	LastLoginAt        *time.Time `json:"last_login_at"`
	LastLoginIP        *string    `json:"last_login_ip"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// ResetPasswordResponse mengembalikan password sementara satu kali.
type ResetPasswordResponse struct {
	TemporaryPassword string `json:"temporary_password"`
}

// SessionResponse adalah sesi aktif user.
type SessionResponse struct {
	SessionID string    `json:"session_id"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}

// ---------- Role ----------

// ListRolesQuery adalah filter daftar role.
type ListRolesQuery struct {
	Search   string
	IsActive *bool
	Page     int
	PerPage  int
	SortBy   string
	SortDir  string
}

// CreateRoleRequest adalah payload POST /roles.
type CreateRoleRequest struct {
	Code          string  `json:"code" binding:"required,min=2,max=50"`
	Name          string  `json:"name" binding:"required,min=2,max=100"`
	Description   *string `json:"description"`
	IsActive      *bool   `json:"is_active"`
	PermissionIDs []int64 `json:"permission_ids"`
}

// UpdateRoleRequest adalah payload PUT /roles/:id.
type UpdateRoleRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=2,max=100"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

// SetRolePermissionsRequest mengganti seluruh permission role.
type SetRolePermissionsRequest struct {
	PermissionIDs []int64 `json:"permission_ids"`
}

// RoleResponse adalah representasi role.
type RoleResponse struct {
	ID              int64     `json:"id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Description     *string   `json:"description"`
	IsSystem        bool      `json:"is_system"`
	IsActive        bool      `json:"is_active"`
	UserCount       int64     `json:"user_count"`
	PermissionCount int64     `json:"permission_count"`
	PermissionIDs   []int64   `json:"permission_ids,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ---------- Permission ----------

// ListPermissionsQuery adalah filter daftar permission.
type ListPermissionsQuery struct {
	Search  string
	Module  string
	Page    int
	PerPage int
	SortBy  string
	SortDir string
}

// CreatePermissionRequest adalah payload POST /permissions. Format code: modul.aksi.
type CreatePermissionRequest struct {
	Code        string  `json:"code" binding:"required,min=3,max=100"`
	Description *string `json:"description" binding:"omitempty,max=255"`
}

// UpdatePermissionRequest hanya mengubah deskripsi (code bersifat tetap karena dipakai di kode program).
type UpdatePermissionRequest struct {
	Description *string `json:"description" binding:"omitempty,max=255"`
}

// PermissionResponse adalah representasi permission.
type PermissionResponse struct {
	ID          int64   `json:"id"`
	Code        string  `json:"code"`
	Module      string  `json:"module"`
	Action      string  `json:"action"`
	Description *string `json:"description"`
}

// PermissionGroup mengelompokkan permission per modul (untuk matriks role).
type PermissionGroup struct {
	Module      string               `json:"module"`
	Permissions []PermissionResponse `json:"permissions"`
}

// Package user_rbac mengelola User, Role, dan Permission (RBAC granular).
package user_rbac

import (
	"time"

	"gorm.io/gorm"
)

// User memetakan tabel users.
type User struct {
	ID                 int64          `gorm:"primaryKey" json:"id"`
	Username           string         `gorm:"column:username" json:"username"`
	Email              *string        `gorm:"column:email" json:"email"`
	PasswordHash       string         `gorm:"column:password_hash" json:"-"`
	FullName           string         `gorm:"column:full_name" json:"full_name"`
	RoleID             int64          `gorm:"column:role_id" json:"role_id"`
	EmployeeID         *int64         `gorm:"column:employee_id" json:"employee_id"`
	Phone              *string        `gorm:"column:phone" json:"phone"`
	IsActive           bool           `gorm:"column:is_active" json:"is_active"`
	MustChangePassword bool           `gorm:"column:must_change_password" json:"must_change_password"`
	FailedLoginCount   int            `gorm:"column:failed_login_count" json:"-"`
	LockedUntil        *time.Time     `gorm:"column:locked_until" json:"locked_until"`
	LastLoginAt        *time.Time     `gorm:"column:last_login_at" json:"last_login_at"`
	LastLoginIP        *string        `gorm:"column:last_login_ip" json:"last_login_ip"`
	CreatedAt          time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Role *Role `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

// TableName memetakan ke tabel users.
func (User) TableName() string { return "users" }

// Role memetakan tabel roles.
type Role struct {
	ID          int64          `gorm:"primaryKey" json:"id"`
	Code        string         `gorm:"column:code" json:"code"`
	Name        string         `gorm:"column:name" json:"name"`
	Description *string        `gorm:"column:description" json:"description"`
	IsSystem    bool           `gorm:"column:is_system" json:"is_system"`
	IsActive    bool           `gorm:"column:is_active" json:"is_active"`
	CreatedAt   time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Permissions []Permission `gorm:"many2many:role_permissions;joinForeignKey:role_id;joinReferences:permission_id" json:"permissions,omitempty"`
}

// TableName memetakan ke tabel roles.
func (Role) TableName() string { return "roles" }

// Permission memetakan tabel permissions.
type Permission struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"column:code" json:"code"`
	Module      string    `gorm:"column:module" json:"module"`
	Action      string    `gorm:"column:action" json:"action"`
	Description *string   `gorm:"column:description" json:"description"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName memetakan ke tabel permissions.
func (Permission) TableName() string { return "permissions" }

// RolePermission memetakan tabel role_permissions.
type RolePermission struct {
	RoleID       int64 `gorm:"column:role_id;primaryKey"`
	PermissionID int64 `gorm:"column:permission_id;primaryKey"`
}

// TableName memetakan ke tabel role_permissions.
func (RolePermission) TableName() string { return "role_permissions" }

// UserPermissionOverride memetakan tabel user_permission_overrides.
type UserPermissionOverride struct {
	UserID       int64 `gorm:"column:user_id;primaryKey" json:"user_id"`
	PermissionID int64 `gorm:"column:permission_id;primaryKey" json:"permission_id"`
	IsGranted    bool  `gorm:"column:is_granted" json:"is_granted"`
}

// TableName memetakan ke tabel user_permission_overrides.
func (UserPermissionOverride) TableName() string { return "user_permission_overrides" }

// Package auth menangani login, refresh token (rotasi), logout, profil, dan menu dinamis.
package auth

import (
	"time"

	"gorm.io/gorm"
)

// User memetakan tabel users (hanya kolom yang dibutuhkan autentikasi).
type User struct {
	ID                 int64          `gorm:"primaryKey"`
	Username           string         `gorm:"column:username"`
	Email              *string        `gorm:"column:email"`
	PasswordHash       string         `gorm:"column:password_hash"`
	FullName           string         `gorm:"column:full_name"`
	RoleID             int64          `gorm:"column:role_id"`
	EmployeeID         *int64         `gorm:"column:employee_id"`
	IsActive           bool           `gorm:"column:is_active"`
	MustChangePassword bool           `gorm:"column:must_change_password"`
	FailedLoginCount   int            `gorm:"column:failed_login_count"`
	LockedUntil        *time.Time     `gorm:"column:locked_until"`
	LastLoginAt        *time.Time     `gorm:"column:last_login_at"`
	LastLoginIP        *string        `gorm:"column:last_login_ip"`
	CreatedAt          time.Time      `gorm:"column:created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index"`

	Role Role `gorm:"foreignKey:RoleID"`
}

// TableName memetakan ke tabel users.
func (User) TableName() string { return "users" }

// Role memetakan tabel roles.
type Role struct {
	ID       int64  `gorm:"primaryKey"`
	Code     string `gorm:"column:code"`
	Name     string `gorm:"column:name"`
	IsActive bool   `gorm:"column:is_active"`
}

// TableName memetakan ke tabel roles.
func (Role) TableName() string { return "roles" }

// Menu memetakan tabel menus.
type Menu struct {
	ID             int64   `gorm:"primaryKey"`
	Code           string  `gorm:"column:code"`
	Title          string  `gorm:"column:title"`
	Icon           *string `gorm:"column:icon"`
	Path           *string `gorm:"column:path"`
	ParentID       *int64  `gorm:"column:parent_id"`
	PermissionCode *string `gorm:"column:permission_code"`
	SortOrder      int     `gorm:"column:sort_order"`
	IsActive       bool    `gorm:"column:is_active"`
}

// TableName memetakan ke tabel menus.
func (Menu) TableName() string { return "menus" }

package auth

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// Repository adalah akses data modul auth.
type Repository interface {
	FindByUsername(ctx context.Context, username string) (*User, error)
	FindByID(ctx context.Context, id int64) (*User, error)
	EffectivePermissions(ctx context.Context, userID, roleID int64) ([]string, error)
	RecordLoginSuccess(ctx context.Context, userID int64, ip string) error
	RecordLoginFailure(ctx context.Context, userID int64, newCount int, lockedUntil *time.Time) error
	UpdatePassword(ctx context.Context, userID int64, hash string) error
	ListActiveMenus(ctx context.Context) ([]Menu, error)
	WriteAudit(ctx context.Context, entry *middleware.AuditLog) error
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) FindByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	err := r.db.WithContext(ctx).Preload("Role").
		Where("lower(username) = lower(?)", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindByID(ctx context.Context, id int64) (*User, error) {
	var u User
	if err := r.db.WithContext(ctx).Preload("Role").First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// EffectivePermissions = permission role + override yang diberikan - override yang dicabut.
func (r *repository) EffectivePermissions(ctx context.Context, userID, roleID int64) ([]string, error) {
	var codes []string
	err := r.db.WithContext(ctx).Raw(`
		SELECT code FROM (
			SELECT p.code
			FROM role_permissions rp
			JOIN permissions p ON p.id = rp.permission_id
			WHERE rp.role_id = ?
			  AND NOT EXISTS (SELECT 1 FROM user_permission_overrides o
			                  WHERE o.user_id = ? AND o.permission_id = p.id AND o.is_granted = FALSE)
			UNION
			SELECT p.code
			FROM user_permission_overrides o
			JOIN permissions p ON p.id = o.permission_id
			WHERE o.user_id = ? AND o.is_granted = TRUE
		) x ORDER BY code`, roleID, userID, userID).Scan(&codes).Error
	return codes, err
}

func (r *repository) RecordLoginSuccess(ctx context.Context, userID int64, ip string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Updates(map[string]any{
		"failed_login_count": 0,
		"locked_until":       nil,
		"last_login_at":      time.Now(),
		"last_login_ip":      ip,
	}).Error
}

func (r *repository) RecordLoginFailure(ctx context.Context, userID int64, newCount int, lockedUntil *time.Time) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Updates(map[string]any{
		"failed_login_count": newCount,
		"locked_until":       lockedUntil,
	}).Error
}

func (r *repository) UpdatePassword(ctx context.Context, userID int64, hash string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Updates(map[string]any{
		"password_hash":        hash,
		"must_change_password": false,
	}).Error
}

func (r *repository) ListActiveMenus(ctx context.Context) ([]Menu, error) {
	var menus []Menu
	err := r.db.WithContext(ctx).Where("is_active = TRUE").Order("sort_order, id").Find(&menus).Error
	return menus, err
}

func (r *repository) WriteAudit(ctx context.Context, entry *middleware.AuditLog) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

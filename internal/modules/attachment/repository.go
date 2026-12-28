package attachment

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// Repository adalah akses data modul attachment.
type Repository interface {
	List(ctx context.Context, ownerTable string, ownerID int64, category string) ([]Attachment, error)
	Get(ctx context.Context, id int64) (*Attachment, error)
	Create(ctx context.Context, a *Attachment) error
	SoftDelete(ctx context.Context, id int64) error
	OwnerExists(ctx context.Context, ownerTable string, ownerID int64) (bool, error)
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) List(ctx context.Context, ownerTable string, ownerID int64, category string) ([]Attachment, error) {
	tx := r.db.WithContext(ctx).Where("owner_table = ? AND owner_id = ?", ownerTable, ownerID)
	if category != "" {
		tx = tx.Where("category = ?", category)
	}
	var rows []Attachment
	err := tx.Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) Get(ctx context.Context, id int64) (*Attachment, error) {
	var a Attachment
	if err := r.db.WithContext(ctx).First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) Create(ctx context.Context, a *Attachment) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *repository) SoftDelete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&Attachment{}, id).Error
}

// OwnerExists memeriksa baris pemilik. ownerTable sudah divalidasi terhadap whitelist Owners oleh service.
func (r *repository) OwnerExists(ctx context.Context, ownerTable string, ownerID int64) (bool, error) {
	if _, ok := Owners[ownerTable]; !ok {
		return false, fmt.Errorf("owner table %q tidak diizinkan", ownerTable)
	}
	var n int64
	err := r.db.WithContext(ctx).Table(ownerTable).Where("id = ? AND deleted_at IS NULL", ownerID).Count(&n).Error
	return n > 0, err
}

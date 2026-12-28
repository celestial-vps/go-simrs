// Package attachment menyimpan lampiran berkas (scan KTP/kartu, foto pasien, bukti pengaduan, dll.) ke UPLOAD_DIR
// dengan checksum SHA-256 dan metadata di tabel attachments. Unduhan selalu melalui API yang terautentikasi.
package attachment

import (
	"time"

	"gorm.io/gorm"
)

// Attachment memetakan tabel attachments.
type Attachment struct {
	ID             int64          `gorm:"primaryKey"`
	OwnerTable     string         `gorm:"column:owner_table"`
	OwnerID        int64          `gorm:"column:owner_id"`
	Category       string         `gorm:"column:category"`
	FileName       string         `gorm:"column:file_name"`
	FilePath       string         `gorm:"column:file_path"`
	MimeType       *string        `gorm:"column:mime_type"`
	FileSize       *int64         `gorm:"column:file_size"`
	ChecksumSHA256 *string        `gorm:"column:checksum_sha256"`
	UploadedBy     *int64         `gorm:"column:uploaded_by"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName memetakan ke tabel attachments.
func (Attachment) TableName() string { return "attachments" }

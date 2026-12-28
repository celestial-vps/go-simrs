package attachment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis lampiran.
type Service interface {
	List(ctx context.Context, ownerTable string, ownerID int64, category string) ([]AttachmentResponse, error)
	Get(ctx context.Context, id int64) (*Attachment, error)
	Upload(ctx context.Context, in UploadInput) (*AttachmentResponse, error)
	// Open mengembalikan path absolut berkas yang aman dibaca (berada di dalam UPLOAD_DIR).
	Open(ctx context.Context, id int64) (*Attachment, string, error)
	Delete(ctx context.Context, id int64) error
}

type service struct {
	repo Repository
	root string
}

// NewService membuat Service; uploadDir dibuat bila belum ada.
func NewService(repo Repository, uploadDir string) (Service, error) {
	root, err := filepath.Abs(uploadDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, fmt.Errorf("gagal membuat UPLOAD_DIR %s: %w", root, err)
	}
	return &service{repo: repo, root: root}, nil
}

var (
	reCategory = regexp.MustCompile(`^[A-Z0-9_]{2,40}$`)
	reUnsafe   = regexp.MustCompile(`[^A-Za-z0-9._ -]+`)
)

func toResponse(a *Attachment) AttachmentResponse {
	return AttachmentResponse{ID: a.ID, OwnerTable: a.OwnerTable, OwnerID: a.OwnerID, Category: a.Category, FileName: a.FileName,
		MimeType: a.MimeType, FileSize: a.FileSize, Checksum: a.ChecksumSHA256,
		DownloadURL: fmt.Sprintf("/attachments/%d/download", a.ID), CreatedAt: a.CreatedAt}
}

func (s *service) List(ctx context.Context, ownerTable string, ownerID int64, category string) ([]AttachmentResponse, error) {
	if _, ok := Owners[ownerTable]; !ok {
		return nil, response.Unprocessable("Jenis pemilik lampiran tidak dikenal", map[string]string{"owner_table": "Tidak diizinkan"})
	}
	rows, err := s.repo.List(ctx, ownerTable, ownerID, strings.ToUpper(category))
	if err != nil {
		return nil, err
	}
	out := make([]AttachmentResponse, len(rows))
	for i := range rows {
		out[i] = toResponse(&rows[i])
	}
	return out, nil
}

func (s *service) Get(ctx context.Context, id int64) (*Attachment, error) {
	a, err := s.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.ErrNotFound
		}
		return nil, err
	}
	return a, nil
}

func (s *service) Upload(ctx context.Context, in UploadInput) (*AttachmentResponse, error) {
	if _, ok := Owners[in.OwnerTable]; !ok {
		return nil, response.Unprocessable("Jenis pemilik lampiran tidak dikenal", map[string]string{"owner_table": "Tidak diizinkan"})
	}
	category := strings.ToUpper(strings.TrimSpace(in.Category))
	if category == "" {
		category = "GENERAL"
	}
	if !reCategory.MatchString(category) {
		return nil, response.Unprocessable("Kategori tidak valid", map[string]string{"category": "Huruf besar/angka/underscore, 2-40 karakter"})
	}
	if len(in.Content) == 0 {
		return nil, response.Unprocessable("Berkas kosong", map[string]string{"file": "Wajib diisi"})
	}
	if len(in.Content) > MaxFileSize {
		return nil, response.Unprocessable("Berkas terlalu besar", map[string]string{"file": "Maksimal 10 MB"})
	}
	// Tipe ditentukan dari isi berkas, bukan dari nama/header klien.
	mime := http.DetectContentType(in.Content)
	if i := strings.Index(mime, ";"); i >= 0 {
		mime = mime[:i]
	}
	ext, ok := AllowedMime[mime]
	if !ok {
		return nil, response.Unprocessable("Tipe berkas tidak diizinkan", map[string]string{"file": "Hanya JPG, PNG, WEBP, atau PDF"})
	}
	exists, err := s.repo.OwnerExists(ctx, in.OwnerTable, in.OwnerID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, response.Unprocessable("Data pemilik lampiran tidak ditemukan", map[string]string{"owner_id": "Tidak ditemukan"})
	}

	now := time.Now()
	rel := filepath.Join(in.OwnerTable, now.Format("2006"), now.Format("01"), uuid.NewString()+ext)
	abs := filepath.Join(s.root, rel)
	if err := os.MkdirAll(filepath.Dir(abs), 0o750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(abs, in.Content, 0o640); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(in.Content)
	checksum := hex.EncodeToString(sum[:])
	size := int64(len(in.Content))
	name := strings.TrimSpace(reUnsafe.ReplaceAllString(filepath.Base(in.FileName), "_"))
	if name == "" || name == "." {
		name = "lampiran" + ext
	}
	if len(name) > 200 {
		name = name[len(name)-200:]
	}
	a := &Attachment{OwnerTable: in.OwnerTable, OwnerID: in.OwnerID, Category: category, FileName: name,
		FilePath: filepath.ToSlash(rel), MimeType: &mime, FileSize: &size, ChecksumSHA256: &checksum}
	if in.UploadedBy > 0 {
		a.UploadedBy = &in.UploadedBy
	}
	if err := s.repo.Create(ctx, a); err != nil {
		_ = os.Remove(abs)
		return nil, err
	}
	out := toResponse(a)
	return &out, nil
}

func (s *service) Open(ctx context.Context, id int64) (*Attachment, string, error) {
	a, err := s.Get(ctx, id)
	if err != nil {
		return nil, "", err
	}
	abs := filepath.Clean(filepath.Join(s.root, filepath.FromSlash(a.FilePath)))
	if !strings.HasPrefix(abs, s.root+string(os.PathSeparator)) {
		return nil, "", response.ErrForbidden
	}
	if _, err := os.Stat(abs); err != nil {
		return nil, "", response.NewError(http.StatusGone, "Berkas fisik tidak ditemukan di penyimpanan")
	}
	return a, abs, nil
}

// Delete menghapus lampiran secara soft delete; berkas fisik dipertahankan untuk jejak audit rekam medis.
func (s *service) Delete(ctx context.Context, id int64) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	return s.repo.SoftDelete(ctx, id)
}

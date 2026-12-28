package attachment

import "time"

// MaxFileSize adalah ukuran maksimal satu berkas (10 MB).
const MaxFileSize = 10 << 20

// OwnerRule menentukan tabel pemilik yang diizinkan beserta permission baca/tulisnya.
type OwnerRule struct {
	ViewPerms  []string
	WritePerms []string
}

// Owners adalah whitelist tabel pemilik lampiran.
var Owners = map[string]OwnerRule{
	"patients": {ViewPerms: []string{"pasien.view"}, WritePerms: []string{"pasien.create", "pasien.update"}},
	// Lampiran rekam medis (foto lesi, gambar asesmen, dokumen penunjang luar) melekat pada kunjungan.
	"registrations": {ViewPerms: []string{"registrasi.view", "rme.view", "igd.view", "ranap.view", "icu.view"},
		WritePerms: []string{"registrasi.create", "registrasi.update", "rme.create", "rme.update", "igd.create", "ranap.create", "icu.create"}},
	"complaint_tickets": {ViewPerms: []string{"customer_care.view"}, WritePerms: []string{"customer_care.create", "customer_care.update"}},
	"admissions":        {ViewPerms: []string{"adt.view"}, WritePerms: []string{"adt.create", "adt.update"}},
	// Key image radiologi (JPG/PNG ekspor PACS) untuk viewer & ekspertise.
	"rad_orders": {ViewPerms: []string{"radiologi.view", "rme.view", "ranap.view", "igd.view", "icu.view"},
		WritePerms: []string{"radiologi.create", "radiologi.update"}},
	"lab_orders":   {ViewPerms: []string{"lab.view", "rme.view", "ranap.view"}, WritePerms: []string{"lab.create", "lab.update"}},
	"or_schedules": {ViewPerms: []string{"operasi.view"}, WritePerms: []string{"operasi.create", "operasi.update"}},
}

// AllowedMime adalah tipe berkas yang diterima beserta ekstensinya.
var AllowedMime = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"application/pdf": ".pdf",
}

// UploadInput adalah data unggahan yang sudah dibaca controller.
type UploadInput struct {
	OwnerTable string
	OwnerID    int64
	Category   string
	FileName   string
	Content    []byte
	UploadedBy int64
}

// AttachmentResponse adalah metadata lampiran.
type AttachmentResponse struct {
	ID          int64     `json:"id"`
	OwnerTable  string    `json:"owner_table"`
	OwnerID     int64     `json:"owner_id"`
	Category    string    `json:"category"`
	FileName    string    `json:"file_name"`
	MimeType    *string   `json:"mime_type"`
	FileSize    *int64    `json:"file_size"`
	Checksum    *string   `json:"checksum_sha256"`
	DownloadURL string    `json:"download_url"`
	CreatedAt   time.Time `json:"created_at"`
}

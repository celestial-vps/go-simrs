// Package clinical berisi helper lintas modul pelayanan medis: identitas tenaga kesehatan yang login,
// status registrasi, dan tanda tangan elektronik (hash SHA-256 isi dokumen + penanda tangan + waktu).
package clinical

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Staff adalah tenaga kesehatan yang terhubung dengan akun login.
type Staff struct {
	UserID       int64
	EmployeeID   int64
	DoctorID     *int64
	FullName     string
	Profession   string
	EmployeeType string
}

// IsTrainee: PPDS/Koas wajib disupervisi DPJP.
func (s *Staff) IsTrainee() bool { return s.EmployeeType == "PPDS" || s.EmployeeType == "KOAS" }

// IsDoctor memberi tahu apakah tenaga medis berprofesi dokter.
func (s *Staff) IsDoctor() bool { return strings.HasPrefix(s.Profession, "DOKTER") }

// DisplayProfession menghasilkan kode profesi CPPT (DOKTER, PERAWAT, BIDAN, GIZI, APOTEKER, ...).
func (s *Staff) DisplayProfession() string {
	switch {
	case s.IsDoctor():
		if s.IsTrainee() {
			return "PPDS"
		}
		return "DOKTER"
	case s.Profession == "AHLI_GIZI":
		return "GIZI"
	default:
		return s.Profession
	}
}

// CurrentStaff membaca pegawai (dan profil dokter bila ada) dari akun login.
func CurrentStaff(ctx context.Context, db *gorm.DB, userID int64) (*Staff, error) {
	var rows []struct {
		EmployeeID   *int64
		DoctorID     *int64
		FullName     string
		Profession   string
		EmployeeType string
	}
	err := db.WithContext(ctx).Raw(`
		SELECT u.employee_id, d.id AS doctor_id,
		       trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)) AS full_name, e.profession, e.employee_type
		FROM users u
		JOIN employees e ON e.id = u.employee_id AND e.deleted_at IS NULL
		LEFT JOIN doctors d ON d.employee_id = e.id AND d.deleted_at IS NULL
		WHERE u.id = ? AND u.deleted_at IS NULL`, userID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || rows[0].EmployeeID == nil {
		return nil, response.NewError(422, "Akun Anda belum terhubung dengan data pegawai/tenaga kesehatan; hubungi admin untuk menautkan akun ke pegawai")
	}
	r := rows[0]
	return &Staff{UserID: userID, EmployeeID: *r.EmployeeID, DoctorID: r.DoctorID, FullName: r.FullName, Profession: r.Profession, EmployeeType: r.EmployeeType}, nil
}

// RequireDoctor memastikan pengguna adalah dokter (bukan PPDS/Koas bila nonTrainee).
func (s *Staff) RequireDoctor(nonTrainee bool) error {
	if s.DoctorID == nil || !s.IsDoctor() {
		return response.NewError(403, "Hanya dokter yang dapat melakukan aksi ini")
	}
	if nonTrainee && s.IsTrainee() {
		return response.NewError(403, "Aksi ini hanya untuk DPJP, bukan PPDS/Koas")
	}
	return nil
}

// Registration adalah ringkasan registrasi yang sering dipakai validasi klinis.
type Registration struct {
	ID           int64
	PatientID    int64
	VisitType    string
	Status       string
	PolyclinicID *int64
	DoctorID     *int64
	PayerType    string
	BillStatus   string
}

// GetRegistration membaca registrasi; lock=true mengunci baris (FOR UPDATE).
func GetRegistration(ctx context.Context, db *gorm.DB, id int64, lock bool) (*Registration, error) {
	q := `SELECT id, patient_id, visit_type, status, polyclinic_id, doctor_id, payer_type, bill_status
		FROM registrations WHERE id = ? AND deleted_at IS NULL`
	if lock {
		q += " FOR UPDATE"
	}
	var rows []Registration
	if err := db.WithContext(ctx).Raw(q, id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, response.ErrNotFound
	}
	return &rows[0], nil
}

// EnsureOpen menolak pengisian rekam medis pada kunjungan yang batal.
func (r *Registration) EnsureOpen() error {
	if r.Status == "BATAL" {
		return response.Conflict("Kunjungan sudah dibatalkan")
	}
	return nil
}

// Sign menghasilkan hash SHA-256 tanda tangan elektronik dari isi dokumen, penanda tangan, dan waktu.
func Sign(document any, signerEmployeeID int64, at time.Time) (string, error) {
	raw, err := json.Marshal(document)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write(raw)
	h.Write([]byte(fmt.Sprintf("|%d|%s", signerEmployeeID, at.UTC().Format(time.RFC3339Nano))))
	return hex.EncodeToString(h.Sum(nil)), nil
}

// NotFoundOr memetakan gorm.ErrRecordNotFound ke 404.
func NotFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

// Clean mengubah string kosong menjadi nil.
func Clean(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

// ParseTime menerima RFC3339 atau "YYYY-MM-DDTHH:MM" lokal; nil/kosong = sekarang.
func ParseTime(field string, raw *string) (time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return time.Now(), nil
	}
	v := strings.TrimSpace(*raw)
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	for _, l := range []string{"2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02T15:04:05"} {
		if t, err := time.ParseInLocation(l, v, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, response.Unprocessable("Format waktu tidak valid", map[string]string{field: "Format YYYY-MM-DDTHH:MM"})
}

// CanPractice memeriksa STR/SIP dokter (doctors.id) pada tanggal tertentu.
func CanPractice(ctx context.Context, db *gorm.DB, doctorID int64, on time.Time) (bool, error) {
	var ok bool
	err := db.WithContext(ctx).Raw(`SELECT fn_employee_can_practice(d.employee_id, ?::date) FROM doctors d WHERE d.id = ? AND d.deleted_at IS NULL`,
		on.Format("2006-01-02"), doctorID).Scan(&ok).Error
	return ok, err
}

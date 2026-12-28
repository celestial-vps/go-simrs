package response

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// EscapeLike meloloskan karakter wildcard LIKE (% _ \) dari input pengguna.
func EscapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	return strings.ReplaceAll(s, `_`, `\_`)
}

// LikePattern membentuk pola %teks% (huruf kecil) yang aman.
func LikePattern(s string) string {
	return "%" + EscapeLike(strings.ToLower(strings.TrimSpace(s))) + "%"
}

// OrderBy mengembalikan klausa ORDER BY dari whitelist kolom; selain itu fallback.
func OrderBy(sortBy, dir string, allowed map[string]string, fallback string) string {
	col, ok := allowed[sortBy]
	if !ok {
		return fallback
	}
	if strings.EqualFold(dir, "desc") {
		return col + " DESC"
	}
	return col + " ASC"
}

// QueryInt64 membaca query string int64 (0 bila kosong/tidak valid).
func QueryInt64(c *gin.Context, name string) int64 {
	v, err := strconv.ParseInt(c.Query(name), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// QueryInt membaca query string int dengan nilai default.
func QueryInt(c *gin.Context, name string, def int) int {
	v, err := strconv.Atoi(c.Query(name))
	if err != nil {
		return def
	}
	return v
}

// QueryBool membaca query string bool (nil bila kosong/tidak valid).
func QueryBool(c *gin.Context, name string) *bool {
	raw := c.Query(name)
	if raw == "" {
		return nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return nil
	}
	return &b
}

// QueryDate membaca query string tanggal YYYY-MM-DD (nil bila kosong); error 400 bila format salah.
func QueryDate(c *gin.Context, name string) (*time.Time, error) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, nil
	}
	t, err := time.ParseInLocation("2006-01-02", raw, time.Local)
	if err != nil {
		return nil, BadRequest("Format tanggal " + name + " harus YYYY-MM-DD")
	}
	return &t, nil
}

// ParseDate mengubah string YYYY-MM-DD menjadi time.Time (lokal).
func ParseDate(field, raw string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(raw), time.Local)
	if err != nil {
		return time.Time{}, Unprocessable("Format tanggal tidak valid", map[string]string{field: "Format harus YYYY-MM-DD"})
	}
	return t, nil
}

// ParseOptionalDate seperti ParseDate tetapi menerima nil/kosong.
func ParseOptionalDate(field string, raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := ParseDate(field, *raw)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ParseClock memvalidasi jam HH:MM atau HH:MM:SS dan mengembalikan bentuk HH:MM:SS.
func ParseClock(field, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	for _, layout := range []string{"15:04", "15:04:05"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.Format("15:04:05"), nil
		}
	}
	return "", Unprocessable("Format jam tidak valid", map[string]string{field: "Format harus HH:MM"})
}

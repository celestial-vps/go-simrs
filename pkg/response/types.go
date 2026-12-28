package response

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

// Date adalah tanggal tanpa jam (kolom PostgreSQL DATE), diserialisasi sebagai "YYYY-MM-DD".
type Date struct{ time.Time }

// NewDate membuat Date dari time.Time.
func NewDate(t time.Time) Date {
	return Date{time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)}
}

// MarshalJSON -> "YYYY-MM-DD".
func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Format("2006-01-02") + `"`), nil
}

// UnmarshalJSON menerima "YYYY-MM-DD" atau RFC3339.
func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		d.Time = time.Time{}
		return nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		d.Time = t
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return fmt.Errorf("format tanggal harus YYYY-MM-DD")
	}
	d.Time = t
	return nil
}

// Value untuk driver SQL.
func (d Date) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.Format("2006-01-02"), nil
}

// Scan dari driver SQL.
func (d *Date) Scan(v any) error {
	switch t := v.(type) {
	case nil:
		d.Time = time.Time{}
	case time.Time:
		d.Time = t
	case string:
		if len(t) < 10 {
			return fmt.Errorf("nilai tanggal tidak valid: %q", t)
		}
		p, err := time.ParseInLocation("2006-01-02", t[:10], time.Local)
		if err != nil {
			return err
		}
		d.Time = p
	case []byte:
		return d.Scan(string(t))
	default:
		return fmt.Errorf("tidak dapat memindai %T ke Date", v)
	}
	return nil
}

// Clock adalah jam (kolom PostgreSQL TIME), diserialisasi sebagai "HH:MM".
type Clock string

// MarshalJSON -> "HH:MM".
func (c Clock) MarshalJSON() ([]byte, error) {
	s := string(c)
	if len(s) >= 5 {
		s = s[:5]
	}
	return []byte(`"` + s + `"`), nil
}

// Value untuk driver SQL.
func (c Clock) Value() (driver.Value, error) {
	if c == "" {
		return nil, nil
	}
	return string(c), nil
}

// Scan dari driver SQL (TIME datang sebagai string "HH:MM:SS").
func (c *Clock) Scan(v any) error {
	switch t := v.(type) {
	case nil:
		*c = ""
	case string:
		*c = Clock(t)
	case []byte:
		*c = Clock(string(t))
	case time.Time:
		*c = Clock(t.Format("15:04:05"))
	default:
		return fmt.Errorf("tidak dapat memindai %T ke Clock", v)
	}
	return nil
}

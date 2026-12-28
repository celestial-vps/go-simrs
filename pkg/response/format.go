package response

import "time"

// DateString memformat tanggal menjadi "YYYY-MM-DD".
func DateString(t time.Time) string { return t.Format("2006-01-02") }

// DatePtr memformat *time.Time menjadi *string "YYYY-MM-DD" (nil tetap nil).
func DatePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

// ClockString memotong nilai TIME PostgreSQL "HH:MM:SS" menjadi "HH:MM".
func ClockString(s string) string {
	if len(s) >= 5 {
		return s[:5]
	}
	return s
}

// Today mengembalikan tanggal hari ini (jam 00:00 waktu lokal).
func Today() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.Local)
}

// DaysBetween menghitung selisih hari kalender (to - from).
func DaysBetween(from, to time.Time) int {
	f := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	t := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(t.Sub(f).Hours() / 24)
}

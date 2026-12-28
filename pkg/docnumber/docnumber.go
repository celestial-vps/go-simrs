// Package docnumber menghasilkan nomor urut dokumen (No. RM, registrasi, booking, antrean, admisi, tiket)
// yang aman dipakai bersamaan, memakai tabel number_sequences (UPSERT ... RETURNING dalam satu statement).
package docnumber

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Next mengembalikan nomor urut berikutnya untuk (docType, period). Period "" = tidak pernah direset.
// Panggil di dalam transaksi bisnis agar nomor ikut rollback bila transaksi gagal.
func Next(ctx context.Context, db *gorm.DB, docType, period string) (int64, error) {
	if len(docType) > 40 {
		return 0, fmt.Errorf("docnumber: docType terlalu panjang (%d)", len(docType))
	}
	var n int64
	err := db.WithContext(ctx).Raw(`
		INSERT INTO number_sequences (doc_type, period_key, last_number) VALUES (?, ?, 1)
		ON CONFLICT (doc_type, period_key)
		DO UPDATE SET last_number = number_sequences.last_number + 1, updated_at = now()
		RETURNING last_number`, docType, period).Scan(&n).Error
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, fmt.Errorf("docnumber: gagal membuat nomor untuk %s", docType)
	}
	return n, nil
}

// Daily membuat nomor berformat PREFIX-YYYYMMDD-NNNNN yang direset setiap hari.
func Daily(ctx context.Context, db *gorm.DB, docType, prefix string, on time.Time, pad int) (string, error) {
	period := on.Format("20060102")
	n, err := Next(ctx, db, docType, period)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%0*d", prefix, period, pad, n), nil
}

// Monthly membuat nomor berformat PREFIX-YYYYMM-NNNNN yang direset setiap bulan.
func Monthly(ctx context.Context, db *gorm.DB, docType, prefix string, on time.Time, pad int) (string, error) {
	period := on.Format("200601")
	n, err := Next(ctx, db, docType, period)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%0*d", prefix, period, pad, n), nil
}

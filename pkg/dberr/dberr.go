// Package dberr menerjemahkan error PostgreSQL (pgconn.PgError) menjadi informasi yang dapat dipakai service.
package dberr

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Kode SQLSTATE yang sering dipakai.
const (
	CodeUniqueViolation     = "23505"
	CodeForeignKeyViolation = "23503"
	CodeCheckViolation      = "23514"
	CodeRaiseException      = "P0001"
)

// PgError mengembalikan *pgconn.PgError bila err berasal dari PostgreSQL.
func PgError(err error) (*pgconn.PgError, bool) {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg, true
	}
	return nil, false
}

// UniqueViolation memberi tahu apakah err adalah pelanggaran UNIQUE dan nama constraint/index-nya.
func UniqueViolation(err error) (string, bool) {
	if pg, ok := PgError(err); ok && pg.Code == CodeUniqueViolation {
		return pg.ConstraintName, true
	}
	return "", false
}

// IsForeignKeyViolation memberi tahu apakah err adalah pelanggaran FOREIGN KEY.
func IsForeignKeyViolation(err error) bool {
	pg, ok := PgError(err)
	return ok && pg.Code == CodeForeignKeyViolation
}

// CheckViolation memberi tahu apakah err adalah pelanggaran CHECK (termasuk RAISE ... USING ERRCODE='check_violation')
// beserta pesan dari database.
func CheckViolation(err error) (string, bool) {
	if pg, ok := PgError(err); ok && (pg.Code == CodeCheckViolation || pg.Code == CodeRaiseException) {
		return pg.Message, true
	}
	return "", false
}

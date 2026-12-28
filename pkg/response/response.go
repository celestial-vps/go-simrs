// Package response menyediakan format JSON standar untuk seluruh endpoint API.
package response

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Meta berisi informasi paginasi.
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Body adalah bentuk standar seluruh respons.
type Body struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    any               `json:"data,omitempty"`
	Meta    *Meta             `json:"meta,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// AppError adalah error bisnis yang membawa HTTP status code.
type AppError struct {
	Status  int
	Message string
	Fields  map[string]string
}

func (e *AppError) Error() string { return e.Message }

// NewError membuat AppError.
func NewError(status int, message string) *AppError {
	return &AppError{Status: status, Message: message}
}

// Error umum yang dipakai service.
var (
	ErrNotFound     = NewError(http.StatusNotFound, "Data tidak ditemukan")
	ErrForbidden    = NewError(http.StatusForbidden, "Anda tidak memiliki akses")
	ErrUnauthorized = NewError(http.StatusUnauthorized, "Sesi tidak valid atau telah berakhir")
)

// BadRequest membuat error 400.
func BadRequest(msg string) *AppError { return NewError(http.StatusBadRequest, msg) }

// Conflict membuat error 409.
func Conflict(msg string) *AppError { return NewError(http.StatusConflict, msg) }

// Unprocessable membuat error 422 dengan detail field.
func Unprocessable(msg string, fields map[string]string) *AppError {
	return &AppError{Status: http.StatusUnprocessableEntity, Message: msg, Fields: fields}
}

// OK mengirim 200.
func OK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, Body{Success: true, Message: message, Data: data})
}

// Created mengirim 201.
func Created(c *gin.Context, message string, data any) {
	c.JSON(http.StatusCreated, Body{Success: true, Message: message, Data: data})
}

// Paginated mengirim data berhalaman.
func Paginated(c *gin.Context, data any, page, perPage int, total int64) {
	totalPages := 0
	if perPage > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(perPage)))
	}
	c.JSON(http.StatusOK, Body{
		Success: true,
		Message: "OK",
		Data:    data,
		Meta:    &Meta{Page: page, PerPage: perPage, Total: total, TotalPages: totalPages},
	})
}

// Fail memetakan error ke respons JSON. Error tak dikenal dilaporkan sebagai 500 tanpa membocorkan detail.
func Fail(c *gin.Context, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		c.AbortWithStatusJSON(appErr.Status, Body{Success: false, Message: appErr.Message, Errors: appErr.Fields})
		return
	}
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		fields := make(map[string]string, len(verrs))
		for _, fe := range verrs {
			fields[toSnake(fe.Field())] = validationMessage(fe)
		}
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, Body{Success: false, Message: "Data yang dikirim tidak valid", Errors: fields})
		return
	}
	_ = c.Error(err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, Body{Success: false, Message: "Terjadi kesalahan pada server"})
}

// Abort mengirim error dengan status dan pesan langsung (dipakai middleware).
func Abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, Body{Success: false, Message: message})
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		return fmt.Sprintf("Minimal %s karakter/nilai", fe.Param())
	case "max":
		return fmt.Sprintf("Maksimal %s karakter/nilai", fe.Param())
	case "oneof":
		return "Harus salah satu dari: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "alphanum":
		return "Hanya huruf dan angka"
	case "gt", "gte":
		return "Nilai terlalu kecil"
	default:
		return "Nilai tidak valid"
	}
}

func toSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r + 32)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// PageQuery adalah parameter paginasi + pencarian umum dari query string.
type PageQuery struct {
	Page    int
	PerPage int
	Search  string
	SortBy  string
	SortDir string // asc | desc
}

// Offset menghitung offset SQL.
func (p PageQuery) Offset() int { return (p.Page - 1) * p.PerPage }

// ParsePage membaca ?page=&per_page=&search=&sort_by=&sort_dir=. per_page dibatasi 1..200.
func ParsePage(c *gin.Context) PageQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 200 {
		perPage = 200
	}
	dir := strings.ToLower(c.DefaultQuery("sort_dir", "asc"))
	if dir != "desc" {
		dir = "asc"
	}
	return PageQuery{
		Page:    page,
		PerPage: perPage,
		Search:  strings.TrimSpace(c.Query("search")),
		SortBy:  strings.TrimSpace(c.Query("sort_by")),
		SortDir: dir,
	}
}

// ParseID membaca parameter path :id sebagai int64 positif.
func ParseID(c *gin.Context, name string) (int64, error) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, BadRequest("ID tidak valid")
	}
	return id, nil
}

// StatusOf memberi status HTTP untuk sebuah error (dipakai middleware audit).
func StatusOf(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Status
	}
	return http.StatusInternalServerError
}

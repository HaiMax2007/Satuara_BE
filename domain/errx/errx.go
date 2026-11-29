// Package errx berisi error bisnis (domain error) aplikasi.
//
// Service & repository cukup mengembalikan error dari package ini (mis. errx.ErrCaseNotFound).
// middlewares.ErrorHandler menerjemahkannya menjadi status HTTP + JSON sesuai kontrak FE:
//
//	{ "error": { "code": "not_found", "message": "...", "fields": { "email": "..." } } }
//
// Error per fitur ada di file <fitur>_errx.go.
package errx

import (
	"errors"
	"maps"
)

// Kind menentukan status HTTP dari sebuah error (lihat middlewares.ErrorHandler).
type Kind int

const (
	KindInvalid      Kind = iota + 1 // 400 Bad Request
	KindUnauthorized                 // 401 Unauthorized
	KindForbidden                    // 403 Forbidden
	KindNotFound                     // 404 Not Found
	KindConflict                     // 409 Conflict
	KindGone                         // 410 Gone
	KindValidation                   // 422 Unprocessable Entity
	KindTooMany                      // 429 Too Many Requests
)

// DomainError adalah error yang pesannya aman ditampilkan ke pengguna.
type DomainError struct {
	Kind    Kind
	Code    string            // kode snake_case untuk FE, mis. "not_found"
	Message string            // pesan Bahasa Indonesia untuk pengguna
	Fields  map[string]string // detail per field (validasi), opsional
}

func (e *DomainError) Error() string {
	return e.Code + ": " + e.Message
}

// Is membuat errors.Is(err, errx.ErrNotFound) bernilai true berdasarkan Code.
// Kontrak FE memakai satu kode "not_found" untuk semua data yang tidak ada, jadi
// errors.Is(err, errx.ErrNotFound) cocok untuk ErrCaseNotFound, ErrDraftNotFound, dst.
func (e *DomainError) Is(target error) bool {
	var t *DomainError
	if errors.As(target, &t) {
		return e.Code == t.Code
	}
	return false
}

// WithMessage menyalin error dengan pesan lain (Code & Kind tetap).
func (e *DomainError) WithMessage(msg string) *DomainError {
	cp := *e
	cp.Message = msg
	return &cp
}

// WithFields menyalin error dengan detail field.
func (e *DomainError) WithFields(fields map[string]string) *DomainError {
	cp := *e
	cp.Fields = maps.Clone(fields)
	return &cp
}

// New membuat DomainError baru.
func New(kind Kind, code, message string) *DomainError {
	return &DomainError{Kind: kind, Code: code, Message: message}
}

// As mengambil DomainError dari sebuah error (termasuk error yang dibungkus).
func As(err error) (*DomainError, bool) {
	var de *DomainError
	if errors.As(err, &de) {
		return de, true
	}
	return nil, false
}

// Validation membuat error 422 "validation_failed" berisi pesan per field.
func Validation(fields map[string]string) *DomainError {
	return ErrValidation.WithFields(fields)
}

// Field membuat error 422 untuk satu field.
func Field(field, message string) *DomainError {
	return Validation(map[string]string{field: message})
}

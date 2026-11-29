package errx

import (
	"encoding/json"
	"errors"
	"reflect"
)

// Error umum yang dipakai lintas fitur.
var (
	ErrNotFound   = New(KindNotFound, "not_found", "Data tidak ditemukan.")
	ErrValidation = New(KindValidation, "validation_failed", "Periksa kembali data yang kamu isi.")

	// ErrInvalidBody: body bukan JSON yang benar (rusak, kosong, atau Content-Type salah).
	ErrInvalidBody = New(KindInvalid, "invalid_body", "Format data tidak valid. Kirim body JSON yang benar.")
	// ErrInvalidForm: form multipart tidak bisa dibaca.
	ErrInvalidForm = New(KindInvalid, "invalid_form", "Format data tidak valid. Kirim form multipart/form-data yang benar.")
)

// Error lapisan API (API key, rate limit, versi). Dipakai middleware.
var (
	// ErrInvalidAPIKey sengaja 403, bukan 401: FE mengarahkan semua 401 ke halaman login.
	ErrInvalidAPIKey = New(KindForbidden, "invalid_api_key", "Klien tidak dikenali. Akses API harus melalui aplikasi SATUARA.")
	ErrRateLimited   = New(KindTooMany, "rate_limited", "Terlalu banyak permintaan. Coba lagi sebentar lagi.")
	ErrUnsupportedV  = New(KindNotFound, "unsupported_api_version", "Versi API ini tidak tersedia.")
)

// InvalidBody mengubah error dari c.Bind().Body(...) menjadi error yang aman untuk FE.
// Pesan asli Go (memuat nama struct) tidak dikirim.
//
//   - tipe data field salah → 422 dengan nama field
//   - selain itu (JSON rusak, body kosong, Content-Type salah) → ErrInvalidBody
func InvalidBody(err error) *DomainError {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		return Field(typeErr.Field, "Harus berupa "+typeName(typeErr.Type)+".")
	}
	return ErrInvalidBody
}

// typeName menerjemahkan tipe Go menjadi nama yang mudah dipahami pengguna.
func typeName(t reflect.Type) string {
	if t == nil {
		return "tipe yang benar"
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "angka bulat"
	case reflect.Float32, reflect.Float64:
		return "angka"
	case reflect.String:
		return "teks"
	case reflect.Bool:
		return "true/false"
	case reflect.Slice, reflect.Array:
		return "daftar (array)"
	default:
		return "objek"
	}
}

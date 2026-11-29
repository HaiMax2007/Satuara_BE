// Package validator mengumpulkan SEMUA field yang salah dalam satu request, lalu mengubahnya menjadi
// errx 422 "validation_failed" dengan map fields (format yang dibaca FE: err.fields).
//
//	v := validator.New()
//	v.Check(len(name) >= 3, "name", "Nama minimal 3 huruf.")
//	if err := v.Err(); err != nil { return err }
package validator

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"satuara_be/domain/errx"
)

// Errors menampung pesan per field. Field yang sama hanya menyimpan pesan pertama.
type Errors struct {
	fields map[string]string
}

// New membuat penampung kosong.
func New() *Errors {
	return &Errors{fields: map[string]string{}}
}

// Check mencatat msg untuk field bila ok bernilai false.
func (v *Errors) Check(ok bool, field, msg string) {
	if !ok {
		v.Add(field, msg)
	}
}

// Add mencatat msg untuk field (bila field belum punya pesan).
func (v *Errors) Add(field, msg string) {
	if _, exists := v.fields[field]; !exists {
		v.fields[field] = msg
	}
}

// Has bernilai true bila field sudah punya pesan.
func (v *Errors) Has(field string) bool {
	_, ok := v.fields[field]
	return ok
}

// Empty bernilai true bila belum ada pelanggaran.
func (v *Errors) Empty() bool { return len(v.fields) == 0 }

// Fields mengembalikan salinan map pelanggaran.
func (v *Errors) Fields() map[string]string {
	out := make(map[string]string, len(v.fields))
	for k, msg := range v.fields {
		out[k] = msg
	}
	return out
}

// Err mengembalikan nil bila valid, atau errx 422 berisi semua field.
func (v *Errors) Err() error {
	if v.Empty() {
		return nil
	}
	return errx.Validation(v.Fields())
}

// Len menghitung jumlah karakter (rune), bukan byte, supaya huruf beraksen dihitung satu.
func Len(s string) int { return utf8.RuneCountInString(s) }

// IsEmail mengecek format email sederhana (satu @, domain berisi titik, tanpa nama tampilan).
func IsEmail(s string) bool {
	if s == "" || len(s) > 254 || strings.ContainsAny(s, " <>") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	_, domain, ok := strings.Cut(s, "@")
	return ok && strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

// ubEmail: email staf UB, termasuk subdomain fakultas (nama@filkom.ub.ac.id). Sama dengan FE.
var ubEmail = regexp.MustCompile(`^[a-z0-9._%+-]+@([a-z0-9-]+\.)*ub\.ac\.id$`)

// IsUBStaffEmail mengecek email (huruf kecil) berakhiran ub.ac.id.
func IsUBStaffEmail(s string) bool { return ubEmail.MatchString(s) }

// HasEmailDomain mengecek email (huruf kecil) berdomain domain atau subdomainnya: dengan domain "ub.ac.id",
// "a@ub.ac.id" dan "a@student.ub.ac.id" diterima, "a@ub.ac.id.evil.com" dan "a@fakeub.ac.id" ditolak.
// Sama dengan isAllowedEmail di FE (src/lib/email-domain.ts).
func HasEmailDomain(email, domain string) bool {
	at := strings.LastIndexByte(email, '@')
	if at <= 0 || domain == "" {
		return false
	}
	d := email[at+1:]
	return d == domain || strings.HasSuffix(d, "."+domain)
}

// NormalizeEmail: huruf kecil + tanpa spasi di ujung. Dipakai sebelum hash/perbandingan.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// CollapseSpaces membuang spasi di ujung dan merapatkan spasi ganda di tengah.
func CollapseSpaces(s string) string { return strings.Join(strings.Fields(s), " ") }

package errx

var (
	ErrFacultyNotFound   = New(KindNotFound, "not_found", "Fakultas tidak ditemukan.")
	ErrCounselorNotFound = New(KindNotFound, "not_found", "Konselor tidak ditemukan.")

	// ErrCounselorBusy: konselor tidak aktif, menjeda penerimaan, atau kuota hari ini habis.
	ErrCounselorBusy = New(KindConflict, "counselor_unavailable", "Konselor ini sedang tidak dapat menerima laporan baru. "+
		"Silakan pilih konselor lain.")
	ErrNoListener = New(KindConflict, "counselor_unavailable", "Belum ada konselor ULTKSP yang tersedia saat ini. Coba lagi nanti.")
)

// Error kelola akun konselor (admin).
var (
	ErrCounselorAccountNotFound = New(KindNotFound, "not_found", "Akun konselor tidak ditemukan.")
	ErrInvalidCounselorStatus   = Field("status", "Status hanya aktif atau nonaktif.")
	ErrEmailTaken               = New(KindConflict, "email_taken", "Email ini sudah terdaftar.").
					WithFields(map[string]string{"email": "Email ini sudah dipakai akun konselor lain."})
)

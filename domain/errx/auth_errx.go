package errx

var (
	ErrUnauthorized = New(KindUnauthorized, "unauthorized", "Sesi kamu sudah berakhir. Silakan masuk lagi.")
	ErrForbidden    = New(KindForbidden, "forbidden", "Kamu tidak memiliki akses ke fitur ini.")

	ErrLoginRejected = New(KindForbidden, "login_rejected", "Akun ini tidak terdaftar di SATUARA. Gunakan email mahasiswa UB "+
		"(@student.ub.ac.id) atau akun konselor yang sudah diundang.")
	ErrCounselorDeactivated = New(KindForbidden, "account_inactive", "Akun konselor ini sedang dinonaktifkan. Hubungi admin unit.")
	ErrInvalidLoginEmail    = Field("email", "Masukkan email UB yang valid.")

	// ErrUserNotFound dipakai repository; login membuat akun baru bila email belum terdaftar.
	ErrUserNotFound = New(KindNotFound, "not_found", "Akun tidak ditemukan.")
)

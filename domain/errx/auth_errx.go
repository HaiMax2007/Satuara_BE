package errx

var (
	ErrUnauthorized = New(KindUnauthorized, "unauthorized", "Sesi kamu sudah berakhir. Silakan masuk lagi.")
	ErrForbidden    = New(KindForbidden, "forbidden", "Kamu tidak memiliki akses ke fitur ini.")

	// ErrUserNotFound dipakai repository; login membuat akun baru bila email belum terdaftar.
	ErrUserNotFound = New(KindNotFound, "not_found", "Akun tidak ditemukan.")
)

// Error login. Code-nya dikirim ke FE lewat redirect /login?error=<code> (lihat src/app/login/page.tsx FE),
// jadi JANGAN diubah tanpa mengubah FE.
var (
	// ErrDomainNotAllowed: email bukan ub.ac.id / subdomainnya.
	ErrDomainNotAllowed = New(KindForbidden, "domain_not_allowed", "SATUARA hanya menerima akun email resmi UB.")
	// ErrEmailNotVerified: Google belum memverifikasi email akun ini (klaim email_verified = false).
	ErrEmailNotVerified = New(KindForbidden, "email_not_verified", "Email akun ini belum terverifikasi.")
	// ErrOAuthDenied: pengguna membatalkan / menolak izin di halaman Google.
	ErrOAuthDenied = New(KindForbidden, "access_denied", "Login dibatalkan.")
	// ErrOAuthSessionExpired: state tidak cocok, cookie flow hilang/kedaluwarsa, atau dari perangkat lain.
	ErrOAuthSessionExpired = New(KindUnauthorized, "session_expired", "Waktu login habis. Silakan coba lagi.")
	// ErrOAuthFailed: kegagalan lain (tukar code, verifikasi ID token).
	ErrOAuthFailed = New(KindUnauthorized, "oauth_failed", "Login belum berhasil. Coba lagi sebentar lagi.")
	// ErrOAuthUnavailable: GOOGLE_CLIENT_ID belum diisi (hanya mungkin di development).
	ErrOAuthUnavailable = New(KindNotFound, "oauth_unavailable", "Login Google belum dikonfigurasi di server.")

	ErrCounselorDeactivated = New(KindForbidden, "account_inactive", "Akun konselor ini sedang dinonaktifkan. Hubungi admin unit.")
	ErrInvalidLoginEmail    = Field("email", "Masukkan email UB yang valid.")
	// ErrDemoLoginDisabled: halaman akun demo dimatikan (AUTH_DEMO_LOGIN=false).
	ErrDemoLoginDisabled = New(KindNotFound, "not_found", "Login demo tidak tersedia.")
)

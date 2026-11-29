package errx

// ErrFileLinkExpired: signed URL bukti salah atau sudah lewat 5 menit.
var ErrFileLinkExpired = New(KindForbidden, "link_expired", "Tautan file sudah kedaluwarsa. Muat ulang halaman tiket.")

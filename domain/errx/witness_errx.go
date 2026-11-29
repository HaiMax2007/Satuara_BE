package errx

var (
	ErrWitnessLinkNotFound = New(KindNotFound, "not_found", "Tautan tanda tangan tidak ditemukan.")
	ErrWitnessLinkInactive = New(KindGone, "link_inactive", "Tautan ini sudah tidak aktif.")
)

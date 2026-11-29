package errx

var (
	ErrCaseNotFound   = New(KindNotFound, "not_found", "Kasus tidak ditemukan.")
	ErrTicketNotFound = New(KindNotFound, "not_found", "Tiket tidak ditemukan.")
	ErrInvalidStage   = Field("stage", "Tahap tidak dikenal.")
)

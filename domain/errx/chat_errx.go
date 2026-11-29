package errx

var (
	ErrConversationNotFound = New(KindNotFound, "not_found", "Percakapan tidak ditemukan.")
	ErrInvalidAfter         = Field("after", "Format waktu harus ISO 8601, mis. 2026-11-28T02:10:00Z.")
)

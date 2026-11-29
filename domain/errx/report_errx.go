package errx

var (
	ErrDraftNotFound    = New(KindNotFound, "not_found", "Draf laporan tidak ditemukan.")
	ErrEvidenceNotFound = New(KindNotFound, "not_found", "Bukti tidak ditemukan.")

	ErrEvidenceSlot     = Field("slot", "Slot bukti harus 1, 2, atau 3.")
	ErrEvidenceMissing  = Field("file", "Pilih file bukti untuk diunggah.")
	ErrEvidenceEmpty    = Field("file", "File bukti kosong.")
	ErrEvidenceTooLarge = Field("file", "Ukuran file maksimal 10 MB.").WithMessage("Ukuran file maksimal 10 MB.")
	ErrEvidenceType     = Field("file", "Gunakan file JPG, PNG, atau PDF.").
				WithMessage("Format file belum didukung. Gunakan JPG, PNG, atau PDF.")
)

package errx

var (
	ErrInvalidWeekStart = Field("weekStart", "weekStart harus tanggal hari Senin (YYYY-MM-DD).")
	ErrInvalidSlotID    = Field("id", "ID slot harus berformat YYYY-MM-DDTHH:MM.")
	ErrSlotCaseNotFound = Field("caseCode", "Tiket tidak ditemukan di daftar tiketmu.")
	ErrSlotCaseFinished = Field("caseCode", "Tiket ini sudah selesai.")
)

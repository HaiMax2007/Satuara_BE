package enums

// Jenis percakapan. Disimpan di kolom conversations.kind.
//   - tiket: ruang chat per laporan (dibuat saat submit)
//   - tanpa_laporan: "ingin didengar dulu" dengan konselor ULTKSP
const (
	ConversationTiket        = "tiket"
	ConversationTanpaLaporan = "tanpa_laporan"
)

// Pengirim pesan. Disimpan di kolom messages.sender.
const (
	SenderPelapor  = "pelapor"
	SenderKonselor = "konselor"
)

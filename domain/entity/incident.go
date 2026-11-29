package entity

// Incident adalah isi kejadian yang disimpan sebagai JSON TERENKRIPSI di report_drafts.incident_enc dan
// cases.incident_enc. Urgensi disimpan di kolom terpisah karena tidak rahasia (dipakai mengurutkan tiket).
type Incident struct {
	Location string `json:"location"`
	Activity string `json:"activity"`
	Story    string `json:"story"`
}

// IsComplete bernilai true bila lokasi, kegiatan, dan cerita sudah diisi.
func (i Incident) IsComplete() bool {
	return i.Location != "" && i.Activity != "" && i.Story != ""
}

// DraftWitness adalah saksi yang diisi pelapor di draf. Disimpan sebagai JSON TERENKRIPSI di
// report_drafts.witnesses_enc; saat laporan dikirim, tiap saksi menjadi baris Witness.
type DraftWitness struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

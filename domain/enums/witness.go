package enums

// Status tautan tanda tangan saksi. Tidak disimpan, dihitung dari waktu kedaluwarsa & pemakaian
// (lihat entity.Witness.LinkStatus).
const (
	WitnessLinkAktif       = "aktif"
	WitnessLinkKedaluwarsa = "kedaluwarsa"
	WitnessLinkTerpakai    = "terpakai"
)

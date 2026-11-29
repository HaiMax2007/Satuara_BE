package enums

// Status akun konselor. Disimpan di kolom counselors.status.
//   - diundang: dibuat admin, belum pernah login (aktif otomatis saat login SSO pertama)
//   - aktif: bisa dipilih pelapor
//   - nonaktif: dinonaktifkan admin, tidak bisa login
const (
	CounselorAktif    = "aktif"
	CounselorDiundang = "diundang"
	CounselorNonaktif = "nonaktif"
)

// ULTKSPFacultyID menandai konselor tingkat universitas (tersedia untuk semua fakultas).
const ULTKSPFacultyID = "*"

// Batas kuota sesi konselor per hari (pengaturan konselor & form admin).
const (
	QuotaMin = 1
	QuotaMax = 8
)

// Mode sesi konseling.
const (
	ModeDaring = "daring"
	ModeLuring = "luring"
)

// IsMode mengecek nilai mode sesi.
func IsMode(s string) bool { return s == ModeDaring || s == ModeLuring }

package contracts

import "context"

// FileStorage adalah "janji" tempat menyimpan file bukti yang SUDAH terenkripsi.
// Ada dua implementasi di internal/infra/storage:
//   - CloudinaryStorage: dipakai jika env CLOUDINARY_URL diisi (wajib di production)
//   - LocalStorage: folder di server, cadangan di development jika CLOUDINARY_URL kosong
//
// key selalu relatif, mis. "evidence/8f3a...". Key (dan URL Cloudinary) disimpan di evidence_files.
type FileStorage interface {
	// Save menyimpan data dengan nama key. url berisi alamat file (Cloudinary) atau kosong (lokal).
	Save(ctx context.Context, key string, data []byte) (url string, err error)
	// Open membaca kembali data (url dari Save, bila ada).
	Open(ctx context.Context, key, url string) ([]byte, error)
	// Delete menghapus file; file yang sudah tidak ada dianggap berhasil.
	Delete(ctx context.Context, key string) error
}

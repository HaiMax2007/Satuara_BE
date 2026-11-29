// Package storage berisi implementasi contracts.FileStorage untuk file bukti yang SUDAH terenkripsi.
//
//   - CloudinaryStorage (cloudinary_storage.go): dipakai bila CLOUDINARY_URL diisi (wajib di production).
//   - LocalStorage (file ini): folder di server, cadangan untuk development.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"

	"satuara_be/domain/contracts"
)

// maxStoredBytes: 10 MB bukti + overhead enkripsi, dengan sedikit ruang.
const maxStoredBytes = 11 << 20

// LocalStorage menyimpan file di folder lewat os.Root (path tidak bisa keluar dari folder).
type LocalStorage struct {
	root *os.Root
}

var _ contracts.FileStorage = (*LocalStorage)(nil)

// NewLocalStorage membuat folder dir (bila belum ada) lalu membukanya sebagai root.
func NewLocalStorage(dir string) (*LocalStorage, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open upload dir: %w", err)
	}
	return &LocalStorage{root: root}, nil
}

// Close menutup folder (dipakai tes).
func (s *LocalStorage) Close() error {
	return s.root.Close()
}

// Save menulis file baru (gagal bila sudah ada). URL selalu kosong: file dibaca lewat Open.
func (s *LocalStorage) Save(_ context.Context, key string, data []byte) (string, error) {
	if err := s.root.MkdirAll(path.Dir(key), 0o700); err != nil {
		return "", fmt.Errorf("create dir for %s: %w", key, err)
	}
	f, err := s.root.OpenFile(key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", fmt.Errorf("create file %s: %w", key, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = s.root.Remove(key)
		return "", fmt.Errorf("write file %s: %w", key, err)
	}
	if err := f.Close(); err != nil {
		_ = s.root.Remove(key)
		return "", fmt.Errorf("close file %s: %w", key, err)
	}
	return "", nil
}

// Open membaca file.
func (s *LocalStorage) Open(_ context.Context, key, _ string) ([]byte, error) {
	f, err := s.root.Open(key)
	if err != nil {
		return nil, fmt.Errorf("open file %s: %w", key, err)
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxStoredBytes))
}

// Delete menghapus file; file yang tidak ada dianggap berhasil.
func (s *LocalStorage) Delete(_ context.Context, key string) error {
	if err := s.root.Remove(key); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete file %s: %w", key, err)
	}
	return nil
}

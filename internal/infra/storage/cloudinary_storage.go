package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"

	"satuara_be/domain/contracts"
)

const cloudinaryTimeout = 30 * time.Second

// errInvalidCloudinaryURL sengaja tidak membungkus error asli (url.Parse memuat API secret).
var errInvalidCloudinaryURL = errors.New("CLOUDINARY_URL tidak valid, format: cloudinary://API_KEY:API_SECRET@CLOUD_NAME")

// CloudinaryStorage menyimpan file di Cloudinary sebagai resource "raw" dengan nama acak. Isinya ciphertext
// AES-256-GCM, jadi tetap tidak terbaca walau URL-nya diketahui.
type CloudinaryStorage struct {
	cld    *cloudinary.Cloudinary
	folder string
	http   *http.Client
}

var _ contracts.FileStorage = (*CloudinaryStorage)(nil)

// NewCloudinaryStorage membuat storage dari CLOUDINARY_URL. Tidak ada panggilan jaringan di sini.
func NewCloudinaryStorage(cloudinaryURL, folder string) (*CloudinaryStorage, error) {
	u, err := url.Parse(cloudinaryURL)
	if err != nil {
		return nil, errInvalidCloudinaryURL
	}
	secret, hasSecret := u.User.Password()
	if u.Scheme != "cloudinary" || u.Host == "" || u.User.Username() == "" || !hasSecret || secret == "" {
		return nil, errInvalidCloudinaryURL
	}
	cld, err := cloudinary.NewFromURL(cloudinaryURL)
	if err != nil {
		return nil, errInvalidCloudinaryURL
	}
	return &CloudinaryStorage{cld: cld, folder: strings.Trim(folder, "/"), http: &http.Client{Timeout: cloudinaryTimeout}}, nil
}

// Save mengunggah data (Overwrite=false: tidak pernah menimpa file lain) dan mengembalikan secure URL.
func (s *CloudinaryStorage) Save(ctx context.Context, key string, data []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer cancel()
	publicID := s.publicID(key)
	res, err := s.cld.Upload.Upload(ctx, bytes.NewReader(data), uploader.UploadParams{
		PublicID:       publicID,
		AssetFolder:    path.Dir(publicID),
		ResourceType:   "raw",
		Overwrite:      api.Bool(false),
		UniqueFilename: api.Bool(false),
	})
	if err != nil {
		return "", fmt.Errorf("cloudinary upload %s: %w", key, err)
	}
	if res.Error.Message != "" {
		return "", fmt.Errorf("cloudinary upload %s: %s", key, res.Error.Message)
	}
	return res.SecureURL, nil
}

// Open mengunduh data dari secure URL hasil Save. Hanya URL res.cloudinary.com yang diizinkan.
func (s *CloudinaryStorage) Open(ctx context.Context, key, fileURL string) ([]byte, error) {
	if !strings.HasPrefix(fileURL, "https://res.cloudinary.com/") {
		return nil, fmt.Errorf("cloudinary open %s: url tidak valid", key)
	}
	ctx, cancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cloudinary open %s: %w", key, err)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloudinary open %s: %w", key, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cloudinary open %s: status %d", key, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxStoredBytes))
}

// Delete menghapus file dan cache CDN-nya. "not found" dianggap berhasil.
func (s *CloudinaryStorage) Delete(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer cancel()
	res, err := s.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID:     s.publicID(key),
		ResourceType: "raw",
		Invalidate:   api.Bool(true),
	})
	if err != nil {
		return fmt.Errorf("cloudinary destroy %s: %w", key, err)
	}
	if res.Error.Message != "" {
		return fmt.Errorf("cloudinary destroy %s: %s", key, res.Error.Message)
	}
	if res.Result != "ok" && res.Result != "not found" {
		return fmt.Errorf("cloudinary destroy %s: result %q", key, res.Result)
	}
	return nil
}

func (s *CloudinaryStorage) publicID(key string) string {
	if s.folder == "" {
		return key
	}
	return s.folder + "/" + key
}

// Package config membaca semua pengaturan aplikasi dari environment variable.
// Nilainya diisi oleh compose.dev.yaml / compose.prod.yaml dari file .env.
package config

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Config berisi seluruh pengaturan aplikasi. Field rahasia (kunci, password) tidak pernah dicetak ke log.
type Config struct {
	AppEnv string // "development" atau "production"
	Port   string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// SessionSecret menandatangani cookie perangkat dan signed URL bukti.
	SessionSecret []byte
	// EncryptionKey (32 byte) untuk AES-256-GCM: isi laporan, pesan, data saksi, file bukti.
	EncryptionKey []byte
	// EmailHMACKey (32 byte) untuk hash email login (HMAC-SHA256).
	EmailHMACKey []byte

	CORSOrigins []string
	FEBaseURL   string // tujuan redirect setelah login & dasar link email saksi

	CloudinaryURL    string // cloudinary://API_KEY:API_SECRET@CLOUD_NAME (rahasia)
	CloudinaryFolder string
	UploadDir        string // folder bukti terenkripsi bila CLOUDINARY_URL kosong (development)

	// Login Google (OAuth 2.0 / OpenID Connect).
	GoogleClientID     string
	GoogleClientSecret string // rahasia
	// OAuthRedirectURL harus terdaftar di Google Cloud Console (Authorized redirect URIs). Default lewat
	// proxy FE: FE_BASE_URL + /api/v1/auth/oauth/callback, supaya cookie sesi ada di domain FE.
	OAuthRedirectURL   string
	AllowedEmailDomain string // email boleh login: domain ini atau subdomainnya, mis. ub.ac.id
	// AuthDemoLogin menyalakan halaman "masuk dengan akun demo" (default: development saja).
	AuthDemoLogin bool

	AdminEmails []string // email (huruf kecil) yang login sebagai admin

	SessionTTL     time.Duration
	CaseDeadline   time.Duration
	WitnessLinkTTL time.Duration

	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	SeedDemo bool // seed data demo juga di production (Final Day)

	SessionCookieName string
	DeviceCookieName  string

	RateLimitDevicePerMin    int
	RateLimitNewDevicePerMin int
	TrustedProxies           []string

	// APIKeys: nama klien → key. Dibaca dari API_KEYS="fe-web:<key>,staging:<key>".
	APIKeys        map[string]string
	APIKeyRequired bool

	APIVersions           []string // versi aktif, mis. ["v1"] atau ["v1","v2"]
	APIDeprecatedVersions []string
	APISunset             string // tanggal HTTP (RFC 1123) untuk header Sunset, opsional
}

// LoadConfig membaca env lalu memastikan nilai penting sudah benar.
// Error yang dikembalikan tidak pernah memuat nilai rahasia.
func LoadConfig() (*Config, error) {
	cfg := &Config{
		// Default "production" supaya data demo tidak pernah masuk tanpa sengaja.
		AppEnv: getEnv("APP_ENV", "production"),
		Port:   getEnv("PORT", "4010"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		CORSOrigins: splitList(getEnv("CORS_ORIGINS", "http://localhost:3000")),
		FEBaseURL:   strings.TrimRight(getEnv("FE_BASE_URL", "http://localhost:3000"), "/"),

		CloudinaryURL:    os.Getenv("CLOUDINARY_URL"),
		CloudinaryFolder: getEnv("CLOUDINARY_FOLDER", "satuara"),
		UploadDir:        getEnv("UPLOAD_DIR", "uploads"),

		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		AllowedEmailDomain: strings.ToLower(strings.TrimLeft(getEnv("ALLOWED_EMAIL_DOMAIN", "ub.ac.id"), "@.")),

		AdminEmails: splitList(strings.ToLower(getEnv("ADMIN_EMAILS", "admin.satuara@ub.ac.id"))),

		SMTPHost:     os.Getenv("SMTP_HOST"),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUser:     os.Getenv("SMTP_USER"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:     getEnv("SMTP_FROM", "SATUARA <no-reply@satuara.local>"),

		SessionCookieName: getEnv("SESSION_COOKIE_NAME", "satuara_session"),
		DeviceCookieName:  getEnv("DEVICE_COOKIE_NAME", "satuara_device"),

		TrustedProxies: splitList(getEnv("TRUSTED_PROXIES", "127.0.0.1,::1,172.16.0.0/12,10.0.0.0/8,192.168.0.0/16")),

		APIVersions:           splitList(getEnv("API_VERSIONS", "v1")),
		APIDeprecatedVersions: splitList(os.Getenv("API_DEPRECATED_VERSIONS")),
		APISunset:             os.Getenv("API_SUNSET"),
	}

	var errs []error
	collect := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	var err error
	cfg.SeedDemo, err = getBool("SEED_DEMO", false)
	collect(err)
	cfg.APIKeyRequired, err = getBool("APIKEY_REQUIRED", true)
	collect(err)
	cfg.AuthDemoLogin, err = getBool("AUTH_DEMO_LOGIN", cfg.IsDevelopment())
	collect(err)
	cfg.OAuthRedirectURL = getEnv("OAUTH_REDIRECT_URL", cfg.FEBaseURL+"/api/v1/auth/oauth/callback")

	sessionHours, err := getInt("SESSION_TTL_HOURS", 12, 1, 24*30)
	collect(err)
	cfg.SessionTTL = time.Duration(sessionHours) * time.Hour
	deadlineDays, err := getInt("CASE_DEADLINE_DAYS", 14, 1, 365)
	collect(err)
	cfg.CaseDeadline = time.Duration(deadlineDays) * 24 * time.Hour
	witnessHours, err := getInt("WITNESS_LINK_TTL_HOURS", 168, 1, 24*90)
	collect(err)
	cfg.WitnessLinkTTL = time.Duration(witnessHours) * time.Hour

	cfg.RateLimitDevicePerMin, err = getInt("RATE_LIMIT_DEVICE_PER_MIN", 600, 10, 100000)
	collect(err)
	cfg.RateLimitNewDevicePerMin, err = getInt("RATE_LIMIT_NEW_DEVICE_PER_MIN", 120, 1, 100000)
	collect(err)

	if s := os.Getenv("SESSION_SECRET"); len(s) < 32 {
		errs = append(errs, errors.New("SESSION_SECRET wajib diisi, minimal 32 karakter"))
	} else {
		cfg.SessionSecret = []byte(s)
	}
	cfg.EncryptionKey, err = getKey32("ENCRYPTION_KEY")
	collect(err)
	cfg.EmailHMACKey, err = getKey32("EMAIL_HMAC_KEY")
	collect(err)

	cfg.APIKeys, err = parseAPIKeys(os.Getenv("API_KEYS"))
	collect(err)

	if cfg.DBUser == "" || cfg.DBName == "" {
		errs = append(errs, errors.New("DB_USER dan DB_NAME wajib diisi"))
	}
	if (cfg.GoogleClientID == "") != (cfg.GoogleClientSecret == "") {
		errs = append(errs, errors.New("GOOGLE_CLIENT_ID dan GOOGLE_CLIENT_SECRET harus diisi berpasangan"))
	}
	if u, err := url.Parse(cfg.OAuthRedirectURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, errors.New("OAUTH_REDIRECT_URL harus URL lengkap, mis. https://satuara.example/api/v1/auth/oauth/callback"))
	}
	if cfg.AuthDemoLogin && !cfg.ShouldSeedDemo() {
		// Tanpa data demo, akun konselor demo (Dewi) tidak ada dan akan masuk sebagai mahasiswa.
		errs = append(errs, errors.New("AUTH_DEMO_LOGIN=true di production butuh SEED_DEMO=true"))
	}
	if !strings.Contains(cfg.AllowedEmailDomain, ".") {
		errs = append(errs, errors.New("ALLOWED_EMAIL_DOMAIN harus domain, mis. ub.ac.id"))
	}
	if len(cfg.APIVersions) == 0 {
		errs = append(errs, errors.New("API_VERSIONS minimal berisi satu versi, mis. v1"))
	}
	for _, v := range cfg.APIVersions {
		if !slices.Contains(SupportedVersions, v) {
			errs = append(errs, fmt.Errorf("API_VERSIONS: versi %q tidak dikenal (tersedia: %s)", v, strings.Join(SupportedVersions, ", ")))
		}
	}

	if !cfg.IsDevelopment() {
		// Production tidak boleh melonggarkan pengaman.
		if !cfg.APIKeyRequired {
			errs = append(errs, errors.New("APIKEY_REQUIRED=false hanya boleh di development"))
		}
		if cfg.CloudinaryURL == "" {
			errs = append(errs, errors.New("CLOUDINARY_URL wajib diisi di production (folder lokal hilang saat container dibuat ulang)"))
		}
		if !cfg.OAuthEnabled() {
			errs = append(errs, errors.New("GOOGLE_CLIENT_ID dan GOOGLE_CLIENT_SECRET wajib diisi di production"))
		}
		if !strings.HasPrefix(cfg.OAuthRedirectURL, "https://") {
			errs = append(errs, errors.New("OAUTH_REDIRECT_URL wajib https di production"))
		}
	}
	if cfg.APIKeyRequired && len(cfg.APIKeys) == 0 {
		errs = append(errs, errors.New("API_KEYS wajib diisi, format nama:key (key minimal 32 karakter)"))
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return cfg, nil
}

// SupportedVersions adalah versi API yang dikenal kode. API_VERSIONS memilih mana yang aktif.
var SupportedVersions = []string{"v1", "v2"}

// IsDevelopment bernilai true jika APP_ENV=development (diset di compose.dev.yaml).
func (c *Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

// ShouldSeedDemo menentukan apakah data demo (fakultas, konselor, kasus contoh) diisi saat start.
func (c *Config) ShouldSeedDemo() bool {
	return c.IsDevelopment() || c.SeedDemo
}

// OAuthEnabled bernilai true bila kredensial Google sudah diisi.
func (c *Config) OAuthEnabled() bool {
	return c.GoogleClientID != "" && c.GoogleClientSecret != ""
}

// CookieSecure: cookie hanya dikirim lewat HTTPS di production.
func (c *Config) CookieSecure() bool {
	return !c.IsDevelopment()
}

// DSN adalah alamat koneksi PostgreSQL. Berisi password, jangan dicetak.
func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode)
}

// IsAdminEmail mengecek apakah email (sudah huruf kecil) terdaftar di ADMIN_EMAILS.
func (c *Config) IsAdminEmail(email string) bool {
	return slices.Contains(c.AdminEmails, email)
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getBool(key string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback, fmt.Errorf("%s harus true atau false", key)
	}
	return v, nil
}

func getInt(key string, fallback, minVal, maxVal int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < minVal || v > maxVal {
		return fallback, fmt.Errorf("%s harus angka bulat %d–%d", key, minVal, maxVal)
	}
	return v, nil
}

// getKey32 membaca kunci dalam base64 (standar atau URL-safe) dan menghasilkan kunci 32 byte.
// Tepat 32 byte → dipakai apa adanya. Lebih dari 32 byte (mis. openssl rand -base64 48) → diturunkan
// dengan SHA-256(nama ‖ ":" ‖ kunci), sehingga entropinya tetap ≥ 256 bit. Kurang dari 32 byte ditolak.
func getKey32(key string) ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil, fmt.Errorf("%s wajib diisi (buat dengan: openssl rand -base64 32)", key)
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding} {
		b, err := enc.DecodeString(raw)
		if err != nil {
			continue
		}
		switch {
		case len(b) == 32:
			return b, nil
		case len(b) > 32:
			sum := sha256.Sum256(append([]byte(key+":"), b...))
			return sum[:], nil
		default:
			return nil, fmt.Errorf("%s minimal 32 byte setelah decode base64 (sekarang %d byte)", key, len(b))
		}
	}
	return nil, fmt.Errorf("%s bukan base64 yang valid", key)
}

// parseAPIKeys membaca "nama:key,nama2:key2". Key minimal 32 karakter, nama unik.
func parseAPIKeys(raw string) (map[string]string, error) {
	keys := map[string]string{}
	for _, item := range splitList(raw) {
		name, key, ok := strings.Cut(item, ":")
		name, key = strings.TrimSpace(name), strings.TrimSpace(key)
		if !ok || name == "" {
			return nil, errors.New("API_KEYS: format setiap item harus nama:key")
		}
		if len(key) < 32 {
			return nil, fmt.Errorf("API_KEYS: key untuk %q minimal 32 karakter", name)
		}
		if _, dup := keys[name]; dup {
			return nil, fmt.Errorf("API_KEYS: nama %q dipakai lebih dari sekali", name)
		}
		keys[name] = key
	}
	return keys, nil
}

func splitList(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

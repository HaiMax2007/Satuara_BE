package unit

import (
	"encoding/base64"
	"strings"
	"testing"

	"satuara_be/internal/config"
)

// setValidEnv mengisi env minimal yang valid. Tidak parallel: t.Setenv mengubah env proses.
func setValidEnv(t *testing.T) {
	t.Helper()
	b64 := func(n int) string { return base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", n))) }
	for k, v := range map[string]string{
		"APP_ENV":              "development",
		"DB_USER":              "u",
		"DB_NAME":              "d",
		"SESSION_SECRET":       strings.Repeat("s", 32),
		"ENCRYPTION_KEY":       b64(32),
		"EMAIL_HMAC_KEY":       b64(32),
		"API_KEYS":             "fe-web:" + strings.Repeat("a", 32),
		"APIKEY_REQUIRED":      "true",
		"API_VERSIONS":         "v1",
		"CLOUDINARY_URL":       "",
		"GOOGLE_CLIENT_ID":     "",
		"GOOGLE_CLIENT_SECRET": "",
		"OAUTH_REDIRECT_URL":   "",
		"AUTH_DEMO_LOGIN":      "",
		"SEED_DEMO":            "",
		"SESSION_TTL_HOURS":    "",
	} {
		t.Setenv(k, v)
	}
}

func TestConfigLoadValid(t *testing.T) {
	setValidEnv(t)
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error: %v", err)
	}
	if len(cfg.EncryptionKey) != 32 || cfg.APIKeys["fe-web"] == "" || cfg.SessionTTL.Hours() != 12 {
		t.Errorf("config tidak sesuai: key=%d apiKeys=%v ttl=%v", len(cfg.EncryptionKey), len(cfg.APIKeys), cfg.SessionTTL)
	}
}

func TestConfigLongKeyIsDerived(t *testing.T) {
	setValidEnv(t)
	long := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("z", 48)))
	t.Setenv("ENCRYPTION_KEY", long)
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() dengan kunci 48 byte error: %v", err)
	}
	if len(cfg.EncryptionKey) != 32 {
		t.Errorf("kunci turunan %d byte; want 32", len(cfg.EncryptionKey))
	}
}

func TestConfigRejects(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantMsg string
	}{
		{"session secret pendek", map[string]string{"SESSION_SECRET": "pendek"}, "SESSION_SECRET"},
		{"kunci enkripsi pendek", map[string]string{"ENCRYPTION_KEY": base64.StdEncoding.EncodeToString([]byte("16-byte-saja!!!!"))}, "ENCRYPTION_KEY"},
		{"api key pendek", map[string]string{"API_KEYS": "fe-web:pendek"}, "API_KEYS"},
		{"api key tanpa nama", map[string]string{"API_KEYS": strings.Repeat("a", 40)}, "API_KEYS"},
		{"api key kosong saat wajib", map[string]string{"API_KEYS": ""}, "API_KEYS"},
		{"versi tidak dikenal", map[string]string{"API_VERSIONS": "v1,v7"}, "v7"},
		{"prod tanpa cloudinary", map[string]string{"APP_ENV": "production"}, "CLOUDINARY_URL"},
		{"prod tanpa api key wajib", map[string]string{"APP_ENV": "production", "APIKEY_REQUIRED": "false"}, "APIKEY_REQUIRED"},
		{"prod tanpa google client", map[string]string{"APP_ENV": "production"}, "GOOGLE_CLIENT_ID"},
		{"prod redirect http", map[string]string{"APP_ENV": "production", "OAUTH_REDIRECT_URL": "http://fe.test/api/v1/auth/oauth/callback"}, "https"},
		{"google client tanpa secret", map[string]string{"GOOGLE_CLIENT_ID": "id.apps.googleusercontent.com"}, "berpasangan"},
		{"redirect bukan url", map[string]string{"OAUTH_REDIRECT_URL": "callback"}, "OAUTH_REDIRECT_URL"},
		{"demo di prod tanpa data demo", map[string]string{"APP_ENV": "production", "AUTH_DEMO_LOGIN": "true"}, "SEED_DEMO"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			_, err := config.LoadConfig()
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("LoadConfig() error = %v; want memuat %q", err, tt.wantMsg)
			}
		})
	}
}

func TestConfigErrorNeverLeaksSecrets(t *testing.T) {
	setValidEnv(t)
	secret := "fe-web:" + strings.Repeat("Q", 10) // terlalu pendek → error
	t.Setenv("API_KEYS", secret)
	_, err := config.LoadConfig()
	if err == nil {
		t.Fatal("want error")
	}
	if strings.Contains(err.Error(), "QQQQQQQQQQ") {
		t.Errorf("pesan error membocorkan key: %v", err)
	}
}

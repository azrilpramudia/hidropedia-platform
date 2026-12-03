package config

import (
	"strings"
	"testing"
)

func setValidConfig(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "test")
	t.Setenv("API_PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/hidropedia?sslmode=disable")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	t.Setenv("DB_MIN_CONNS", "2")
	t.Setenv("DB_MAX_CONNS", "20")
	t.Setenv("DB_CONNECT_TIMEOUT", "5s")
	t.Setenv("DB_HEALTH_TIMEOUT", "2s")
}

func TestLoadReturnsConfiguredValues(t *testing.T) {
	setValidConfig(t)

	config, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if config.DBMinConns != 2 || config.DBMaxConns != 20 {
		t.Fatalf("unexpected pool bounds: min=%d max=%d", config.DBMinConns, config.DBMaxConns)
	}
	if len(config.CORSAllowedOrigins) != 1 || config.CORSAllowedOrigins[0] != "http://localhost:3000" {
		t.Fatalf("unexpected CORS origins: %#v", config.CORSAllowedOrigins)
	}
	if config.StorageRegion != "garage" || config.MaxUploadSize != 5*1024*1024 {
		t.Fatalf("unexpected media storage defaults: region=%q max_upload=%d", config.StorageRegion, config.MaxUploadSize)
	}
}

func TestLoadRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		key    string
		value  string
		unset  bool
		wantIn string
	}{
		{name: "invalid port", key: "API_PORT", value: "70000", wantIn: "API_PORT"},
		{name: "invalid database URL", key: "DATABASE_URL", value: "http://localhost/db", wantIn: "DATABASE_URL"},
		{name: "pool bounds", key: "DB_MIN_CONNS", value: "30", wantIn: "DB_MIN_CONNS"},
		{name: "wildcard origin", key: "CORS_ALLOWED_ORIGINS", value: "*", wantIn: "CORS_ALLOWED_ORIGINS"},
		{name: "invalid storage endpoint", key: "STORAGE_ENDPOINT", value: "ftp://storage.example", wantIn: "STORAGE_ENDPOINT"},
		{name: "upload size below minimum", key: "MAX_UPLOAD_SIZE", value: "1024", wantIn: "MAX_UPLOAD_SIZE"},
		{name: "missing production origin", key: "CORS_ALLOWED_ORIGINS", unset: true, wantIn: "required in production"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setValidConfig(t)
			if test.name == "missing production origin" {
				t.Setenv("APP_ENV", "production")
			}
			if test.unset {
				t.Setenv(test.key, "")
			} else {
				t.Setenv(test.key, test.value)
			}

			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), test.wantIn) {
				t.Fatalf("Load() error = %v, want error containing %q", err, test.wantIn)
			}
		})
	}
}

func TestProductionRequiresStorageCredentialsAndHTTPS(t *testing.T) {
	setValidConfig(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("STORAGE_ENDPOINT", "https://storage.example")
	t.Setenv("MEDIA_PUBLIC_BASE_URL", "https://api.example/api/v1/media")
	t.Setenv("STORAGE_ACCESS_KEY", "")
	t.Setenv("STORAGE_SECRET_KEY", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "STORAGE_ACCESS_KEY") {
		t.Fatalf("Load() error=%v, want missing storage credential error", err)
	}
}

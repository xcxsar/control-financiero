package config

import (
	"testing"
	"time"
)

func setValidBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/cf_db?sslmode=disable")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
}

func TestLoadValidDefaults(t *testing.T) {
	setValidBaseEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load falló: %v", err)
	}
	if cfg.AccessTTL != 15*time.Minute {
		t.Errorf("AccessTTL = %v, esperado 15m", cfg.AccessTTL)
	}
	if cfg.RefreshTTL != 7*24*time.Hour {
		t.Errorf("RefreshTTL = %v, esperado 168h", cfg.RefreshTTL)
	}
	if cfg.HTTPAddr != ":8080" || cfg.HTTPAddrSource != "default" {
		t.Errorf("HTTPAddr = %q (%s), esperado :8080 (default)", cfg.HTTPAddr, cfg.HTTPAddrSource)
	}
}

func TestLoadRejectsShortJWTSecret(t *testing.T) {
	setValidBaseEnv(t)
	t.Setenv("JWT_SECRET", "muy-corto")
	if _, err := Load(""); err == nil {
		t.Fatal("se esperaba error por JWT_SECRET corto")
	}
}

func TestLoadRejectsInvalidTTLRelationship(t *testing.T) {
	setValidBaseEnv(t)
	t.Setenv("ACCESS_TTL", "1h")
	t.Setenv("REFRESH_TTL", "30m")
	if _, err := Load(""); err == nil {
		t.Fatal("se esperaba error cuando REFRESH_TTL <= ACCESS_TTL")
	}
}

func TestLoadRejectsConflictingProxySettings(t *testing.T) {
	setValidBaseEnv(t)
	t.Setenv("TRUSTED_PROXIES", "127.0.0.1")
	t.Setenv("TRUSTED_PROXY_HOPS", "1")
	if _, err := Load(""); err == nil {
		t.Fatal("se esperaba error con TRUSTED_PROXIES y TRUSTED_PROXY_HOPS juntos")
	}
}

func TestLoadRejectsWildcardCORS(t *testing.T) {
	setValidBaseEnv(t)
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	if _, err := Load(""); err == nil {
		t.Fatal("se esperaba error con wildcard CORS")
	}
}

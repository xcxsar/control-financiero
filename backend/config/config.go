// Package config carga y valida la configuración del backend desde
// variables de entorno, con soporte opcional de un archivo .env.
package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const minJWTSecretLen = 32

// Config contiene la configuración fuertemente tipada del backend.
type Config struct {
	DatabaseURL        string
	JWTSecret          string
	AccessTTL          time.Duration
	RefreshTTL         time.Duration
	HTTPAddr           string
	HTTPAddrSource     string
	CORSAllowedOrigins []string
	TrustedProxies     []netip.Prefix
	TrustedProxyHops   int
}

// Load lee el archivo envFile opcional (sin pisar variables ya definidas en el
// entorno) y valida la configuración completa del servidor.
func Load(envFile string) (*Config, error) {
	if err := loadEnvFile(envFile); err != nil {
		return nil, err
	}

	dbURL, err := readDatabaseURL()
	if err != nil {
		return nil, err
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("config: JWT_SECRET es obligatorio")
	}
	if len(jwtSecret) < minJWTSecretLen {
		return nil, fmt.Errorf("config: JWT_SECRET debe tener al menos %d caracteres", minJWTSecretLen)
	}

	accessTTL, err := durationOr("ACCESS_TTL", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	if accessTTL <= 0 {
		return nil, fmt.Errorf("config: ACCESS_TTL debe ser positivo")
	}

	refreshTTL, err := durationOr("REFRESH_TTL", 7*24*time.Hour)
	if err != nil {
		return nil, err
	}
	if refreshTTL <= accessTTL {
		return nil, fmt.Errorf("config: REFRESH_TTL debe ser mayor que ACCESS_TTL")
	}

	httpAddr, httpAddrSource := resolveHTTPAddr()

	origins := listOr("CORS_ALLOWED_ORIGINS", []string{"http://localhost:5173"})
	for _, o := range origins {
		if err := validateOrigin(o); err != nil {
			return nil, fmt.Errorf("config: CORS_ALLOWED_ORIGINS (%q): %w", o, err)
		}
	}

	trustedProxies, err := parsePrefixes("TRUSTED_PROXIES")
	if err != nil {
		return nil, err
	}
	trustedProxyHops, err := intOr("TRUSTED_PROXY_HOPS", 0)
	if err != nil {
		return nil, err
	}
	if trustedProxyHops < 0 {
		return nil, fmt.Errorf("config: TRUSTED_PROXY_HOPS no puede ser negativo")
	}
	if len(trustedProxies) > 0 && trustedProxyHops > 0 {
		return nil, fmt.Errorf("config: TRUSTED_PROXIES y TRUSTED_PROXY_HOPS son mutuamente excluyentes")
	}

	return &Config{
		DatabaseURL:        dbURL,
		JWTSecret:          jwtSecret,
		AccessTTL:          accessTTL,
		RefreshTTL:         refreshTTL,
		HTTPAddr:           httpAddr,
		HTTPAddrSource:     httpAddrSource,
		CORSAllowedOrigins: origins,
		TrustedProxies:     trustedProxies,
		TrustedProxyHops:   trustedProxyHops,
	}, nil
}

// DatabaseURL carga solo DATABASE_URL (útil para comandos CLI como seed-admin
// que no necesitan JWT_SECRET).
func DatabaseURL(envFile string) (string, error) {
	if err := loadEnvFile(envFile); err != nil {
		return "", err
	}
	return readDatabaseURL()
}

func loadEnvFile(envFile string) error {
	if envFile == "" {
		return nil
	}
	if err := godotenv.Load(envFile); err != nil {
		return fmt.Errorf("config: leer %s: %w", envFile, err)
	}
	return nil
}

func readDatabaseURL() (string, error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		return "", fmt.Errorf("config: DATABASE_URL es obligatorio")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return "", fmt.Errorf("config: DATABASE_URL inválida")
	}
	return dsn, nil
}

func resolveHTTPAddr() (addr, source string) {
	if v := strings.TrimSpace(os.Getenv("HTTP_ADDR")); v != "" {
		return v, "HTTP_ADDR"
	}
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		return ":" + p, "PORT"
	}
	return ":8080", "default"
}

func validateOrigin(origin string) error {
	if origin == "*" {
		return fmt.Errorf("no se permite wildcard '*' en CORS")
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("origen inválido (se espera http(s)://host[:puerto])")
	}
	if u.Path != "" && u.Path != "/" {
		return fmt.Errorf("el origen no debe incluir ruta")
	}
	return nil
}

func parsePrefixes(key string) ([]netip.Prefix, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil, nil
	}
	var out []netip.Prefix
	for _, part := range strings.Split(raw, ",") {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		if strings.Contains(item, "/") {
			p, err := netip.ParsePrefix(item)
			if err != nil {
				return nil, fmt.Errorf("config: %s CIDR inválido (%q): %w", key, item, err)
			}
			out = append(out, p)
			continue
		}
		addr, err := netip.ParseAddr(item)
		if err != nil {
			return nil, fmt.Errorf("config: %s IP inválida (%q): %w", key, item, err)
		}
		addr = addr.Unmap()
		out = append(out, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return out, nil
}

func durationOr(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s inválida (%q): %w", key, v, err)
	}
	return d, nil
}

func intOr(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s inválida (%q): %w", key, v, err)
	}
	return n, nil
}

func listOr(key string, fallback []string) []string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	var out []string
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

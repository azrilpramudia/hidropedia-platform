package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv             string
	APIPort            string
	DatabaseURL        string
	CORSAllowedOrigins []string
	DBMinConns         int32
	DBMaxConns         int32
	DBConnectTimeout   time.Duration
	DBHealthTimeout    time.Duration
	SessionTTL         time.Duration
}

func Load() (Config, error) {
	appEnv := env("APP_ENV", "development")
	if appEnv != "development" && appEnv != "test" && appEnv != "production" {
		return Config{}, fmt.Errorf("APP_ENV must be development, test, or production")
	}

	port := env("API_PORT", "8080")
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("API_PORT must be a valid TCP port")
	}

	databaseURL := strings.TrimSpace(env("DATABASE_URL", ""))
	if err := validateDatabaseURL(databaseURL); err != nil {
		return Config{}, err
	}

	originValue, hasOrigins := os.LookupEnv("CORS_ALLOWED_ORIGINS")
	if !hasOrigins || strings.TrimSpace(originValue) == "" {
		if appEnv == "production" {
			return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS is required in production")
		}
		originValue = "http://localhost:3000"
	}
	origins, err := parseOrigins(originValue)
	if err != nil {
		return Config{}, err
	}

	minConns, err := int32Env("DB_MIN_CONNS", 2)
	if err != nil {
		return Config{}, err
	}
	maxConns, err := int32Env("DB_MAX_CONNS", 20)
	if err != nil {
		return Config{}, err
	}
	if minConns < 0 || maxConns < 1 || minConns > maxConns {
		return Config{}, fmt.Errorf("DB_MIN_CONNS and DB_MAX_CONNS must satisfy 0 <= min <= max and max >= 1")
	}

	connectTimeout, err := durationEnv("DB_CONNECT_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}
	healthTimeout, err := durationEnv("DB_HEALTH_TIMEOUT", 2*time.Second)
	if err != nil {
		return Config{}, err
	}
	sessionTTL, err := durationEnv("SESSION_TTL", 12*time.Hour)
	if err != nil {
		return Config{}, err
	}
	if sessionTTL < 5*time.Minute || sessionTTL > 30*24*time.Hour {
		return Config{}, fmt.Errorf("SESSION_TTL must be between 5 minutes and 30 days")
	}

	return Config{
		AppEnv:             appEnv,
		APIPort:            port,
		DatabaseURL:        databaseURL,
		CORSAllowedOrigins: origins,
		DBMinConns:         minConns,
		DBMaxConns:         maxConns,
		DBConnectTimeout:   connectTimeout,
		DBHealthTimeout:    healthTimeout,
		SessionTTL:         sessionTTL,
	}, nil
}

func validateDatabaseURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") || parsed.Hostname() == "" {
		return fmt.Errorf("DATABASE_URL must be a valid PostgreSQL connection URL")
	}
	return nil
}

func parseOrigins(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
			return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS must contain comma-separated HTTP(S) origins without paths")
		}
		normalized := strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host)
		if strings.Contains(normalized, "*") {
			return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS cannot contain wildcard origins")
		}
		if _, exists := seen[normalized]; !exists {
			origins = append(origins, normalized)
			seen[normalized] = struct{}{}
		}
	}
	if len(origins) == 0 {
		return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS must include at least one origin")
	}
	return origins, nil
}

func int32Env(key string, fallback int32) (int32, error) {
	value := env(key, strconv.FormatInt(int64(fallback), 10))
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return int32(parsed), nil
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := env(key, fallback.String())
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 5s", key)
	}
	return parsed, nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

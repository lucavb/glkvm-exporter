// Package config loads exporter configuration from CLI flags and environment
// variables, with flags taking precedence.
package config

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

// AuthMode is how the exporter authenticates to KVMD.
type AuthMode string

const (
	AuthToken AuthMode = "token"
	AuthBasic AuthMode = "basic"
)

// Config holds all runtime configuration for the exporter.
type Config struct {
	KVMURL              string
	KVMUser             string
	KVMPassword         string
	KVMTimeout          time.Duration
	KVMInsecureSkipVerify bool
	Auth                AuthMode

	ListenAddr    string
	TelemetryPath string

	LogLevel  string
	LogFormat string

	CompatPiKVMNames bool
}

// Load parses flags and environment variables and returns a validated Config.
func Load() *Config {
	cfg := &Config{}
	fs := flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	kvmURL := fs.String("kvm.url", envOr("GLKVM_URL", ""), "GLKVM base URL (env: GLKVM_URL)")
	kvmUser := fs.String("kvm.user", envOr("GLKVM_USER", "admin"), "KVMD username (env: GLKVM_USER)")
	kvmPassword := fs.String("kvm.password", envOr("GLKVM_PASSWORD", ""), "KVMD password (env: GLKVM_PASSWORD)")
	kvmPasswordFile := fs.String("kvm.password-file", envOr("GLKVM_PASSWORD_FILE", ""), "Path to password file; overrides --kvm.password (env: GLKVM_PASSWORD_FILE)")
	kvmTimeout := fs.String("kvm.timeout", envOr("GLKVM_TIMEOUT", "8s"), "Per-collect request deadline (env: GLKVM_TIMEOUT)")
	kvmInsecure := fs.Bool("kvm.insecure-skip-verify", envOrBool("GLKVM_INSECURE_SKIP_VERIFY", true), "Skip TLS certificate verification (env: GLKVM_INSECURE_SKIP_VERIFY)")
	kvmAuth := fs.String("kvm.auth", envOr("GLKVM_AUTH", "token"), "Auth mode: token or basic (env: GLKVM_AUTH)")

	listenAddr := fs.String("web.listen-address", envOr("GLKVM_LISTEN_ADDR", ":9236"), "HTTP listen address (env: GLKVM_LISTEN_ADDR)")
	telemetryPath := fs.String("web.telemetry-path", envOr("GLKVM_TELEMETRY_PATH", "/metrics"), "Metrics path (env: GLKVM_TELEMETRY_PATH)")

	logLevel := fs.String("log-level", envOr("GLKVM_LOG_LEVEL", "info"), "Log level: debug, info, warn, error (env: GLKVM_LOG_LEVEL)")
	logFormat := fs.String("log-format", envOr("GLKVM_LOG_FORMAT", "text"), "Log format: text or json (env: GLKVM_LOG_FORMAT)")

	compat := fs.Bool("compat-pikvm-names", envOrBool("GLKVM_COMPAT_PIKVM_NAMES", false), "Also emit pikvm_* gauges for health/ATX/GPIO (env: GLKVM_COMPAT_PIKVM_NAMES)")

	_ = fs.Parse(os.Args[1:])

	password := *kvmPassword
	if *kvmPasswordFile != "" {
		data, err := os.ReadFile(*kvmPasswordFile)
		if err != nil {
			fatalf("cannot read --kvm.password-file %q: %v", *kvmPasswordFile, err)
		}
		password = strings.TrimRight(string(data), "\r\n")
	}

	url := strings.TrimRight(strings.TrimSpace(*kvmURL), "/")
	if url == "" {
		fatalf("--kvm.url (or GLKVM_URL) is required")
	}
	if strings.TrimSpace(password) == "" {
		fatalf("--kvm.password (or GLKVM_PASSWORD / --kvm.password-file) is required")
	}

	timeout, err := time.ParseDuration(*kvmTimeout)
	if err != nil || timeout <= 0 {
		fatalf("invalid --kvm.timeout %q: must be a positive duration", *kvmTimeout)
	}

	auth := AuthMode(strings.ToLower(strings.TrimSpace(*kvmAuth)))
	switch auth {
	case AuthToken, AuthBasic:
	default:
		fatalf("invalid --kvm.auth %q: want token or basic", *kvmAuth)
	}

	switch strings.ToLower(*logLevel) {
	case "debug", "info", "warn", "error":
	default:
		fatalf("invalid --log-level %q", *logLevel)
	}
	switch strings.ToLower(*logFormat) {
	case "text", "json":
	default:
		fatalf("invalid --log-format %q", *logFormat)
	}

	cfg.KVMURL = url
	cfg.KVMUser = *kvmUser
	cfg.KVMPassword = password
	cfg.KVMTimeout = timeout
	cfg.KVMInsecureSkipVerify = *kvmInsecure
	cfg.Auth = auth
	cfg.ListenAddr = *listenAddr
	cfg.TelemetryPath = *telemetryPath
	cfg.LogLevel = strings.ToLower(*logLevel)
	cfg.LogFormat = strings.ToLower(*logFormat)
	cfg.CompatPiKVMNames = *compat
	return cfg
}

// SetupLogger configures the default slog logger from cfg.
func SetupLogger(cfg *Config) {
	var level slog.Level
	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.LevelKey {
				if lv, ok := a.Value.Any().(slog.Level); ok {
					a.Value = slog.StringValue(strings.ToLower(lv.String()))
				}
			}
			return a
		},
	}

	var handler slog.Handler
	if cfg.LogFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(handler))
}

// LogConfig logs configuration with secrets redacted.
func LogConfig(cfg *Config) {
	slog.Info("config loaded",
		"kvm_url", cfg.KVMURL,
		"kvm_user", cfg.KVMUser,
		"kvm_auth", cfg.Auth,
		"kvm_timeout", cfg.KVMTimeout.String(),
		"listen_addr", cfg.ListenAddr,
		"telemetry_path", cfg.TelemetryPath,
		"compat_pikvm_names", cfg.CompatPiKVMNames,
		"log_level", cfg.LogLevel,
		"log_format", cfg.LogFormat,
	)
}

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envOrBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(2)
}
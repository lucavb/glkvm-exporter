package kvmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lucavb/glkvm-exporter/config"
)

func TestCollectTokenAuth(t *testing.T) {
	var gotToken bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login":
			_ = json.NewEncoder(w).Encode(Envelope{OK: true, Result: mustRaw(t, LoginResult{Token: "tok"})})
		default:
			if r.Header.Get("Token") == "tok" {
				gotToken = true
			}
			switch r.URL.Path {
			case "/api/upgrade/version":
				_ = json.NewEncoder(w).Encode(Envelope{OK: true, Result: mustRaw(t, VersionResult{Model: "RM1PE", Version: "1.0"})})
			case "/api/info":
				_ = json.NewEncoder(w).Encode(Envelope{OK: true, Result: mustRaw(t, InfoResult{Health: map[string]any{}})})
			case "/api/streamer":
				_ = json.NewEncoder(w).Encode(Envelope{OK: true, Result: mustRaw(t, StreamerAPIResult{})})
			case "/api/hid", "/api/atx", "/api/msd", "/api/gpio":
				_ = json.NewEncoder(w).Encode(Envelope{OK: true, Result: mustRaw(t, map[string]any{})})
			default:
				http.NotFound(w, r)
			}
		}
	}))
	defer srv.Close()

	cfg := &config.Config{
		KVMURL:              srv.URL,
		KVMUser:             "admin",
		KVMPassword:         "secret",
		KVMInsecureSkipVerify: true,
		Auth:                config.AuthToken,
	}
	c := NewClient(cfg)
	if _, err := c.Collect(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !gotToken {
		t.Fatal("expected Token header on API calls")
	}
}

func mustRaw(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
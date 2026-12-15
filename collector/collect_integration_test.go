package collector

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lucavb/glkvm-exporter/config"
	"github.com/lucavb/glkvm-exporter/kvmd"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestFullCollectHdmiSignal(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/auth/login":
			_ = json.NewEncoder(w).Encode(kvmd.Envelope{OK: true, Result: raw(t, map[string]string{"token": "t"})})
		case "/api/upgrade/version":
			_ = json.NewEncoder(w).Encode(kvmd.Envelope{OK: true, Result: raw(t, map[string]string{"model": "RM1PE", "version": "V1.10.3"})})
		case "/api/info":
			_ = json.NewEncoder(w).Encode(kvmd.Envelope{OK: true, Result: raw(t, map[string]any{
				"health": map[string]any{"cpu": map[string]any{"percent": 10.0}},
				"system": map[string]any{"kvmd": map[string]any{"version": "4.82"}},
			})})
		case "/api/streamer":
			_ = json.NewEncoder(w).Encode(kvmd.Envelope{OK: true, Result: raw(t, map[string]any{
				"streamer": map[string]any{
					"hdmi":   map[string]any{"signal": true, "out_signal": false},
					"source": map[string]any{"online": true, "captured_fps": 60.0},
				},
			})})
		default:
			_ = json.NewEncoder(w).Encode(kvmd.Envelope{OK: true, Result: raw(t, map[string]any{})})
		}
	}))
	defer srv.Close()

	cfg := &config.Config{
		KVMURL:                srv.URL,
		KVMUser:               "admin",
		KVMPassword:           "x",
		KVMTimeout:            mustDuration(t, "8s"),
		KVMInsecureSkipVerify: true,
		Auth:                  config.AuthToken,
	}

	reg := prometheus.NewRegistry()
	New(reg, kvmd.NewClient(cfg), cfg, slog.Default())

	online, err := testutil.GatherAndCount(reg, "glkvm_online")
	if err != nil {
		t.Fatal(err)
	}
	if online < 1 {
		t.Fatalf("expected glkvm_online, got count %d", online)
	}

	n, err := testutil.GatherAndCount(reg, "glkvm_streamer_hdmi_signal")
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatal("missing glkvm_streamer_hdmi_signal")
	}
}

func raw(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustDuration(t *testing.T, s string) time.Duration {
	t.Helper()
	d, err := time.ParseDuration(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
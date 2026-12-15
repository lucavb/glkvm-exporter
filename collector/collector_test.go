package collector

import (
	"log/slog"
	"testing"

	"github.com/lucavb/glkvm-exporter/config"
	"github.com/lucavb/glkvm-exporter/kvmd"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

func TestEmitFromSnapshot(t *testing.T) {
	cfg := &config.Config{
		KVMURL:           "https://kvm.test",
		CompatPiKVMNames: true,
	}
	reg := prometheus.NewRegistry()
	c := New(reg, kvmd.NewClient(cfg), cfg, slog.Default())

	snap := &kvmd.Snapshot{
		Version: kvmd.VersionResult{Model: "RM1PE", Version: "V1.10.3"},
		Info: kvmd.InfoResult{
			System: map[string]any{"kvmd": map[string]any{"version": "4.82"}},
			Health: map[string]any{
				"cpu": map[string]any{"percent": 15.0},
				"mem": map[string]any{"percent": 26.7, "total": 1e9, "available": 7e8},
				"temp": map[string]any{"cpu": 53.5},
				"net": map[string]any{"bytes_recv": 1000.0, "bytes_sent": 2000.0, "rx_rate": 10.0, "tx_rate": 20.0},
			},
		},
		Streamer: kvmd.StreamerAPIResult{
			Streamer: map[string]any{
				"hdmi":   map[string]any{"signal": true, "out_signal": false},
				"source": map[string]any{"online": true, "captured_fps": 60.0, "resolution": map[string]any{"width": 1920.0, "height": 1080.0}},
				"h264":   map[string]any{"online": true, "fps": 60.0, "bitrate": 2000.0},
				"sinks":  map[string]any{"h264": map[string]any{"has_clients": true}},
				"stream": map[string]any{"clients": 0.0},
			},
		},
		ATX: map[string]any{"enabled": false, "leds": map[string]any{"power": false, "hdd": false}},
		HID: map[string]any{"online": true, "busy": false, "keyboard": map[string]any{"online": true}, "mouse": map[string]any{"online": false}},
	}

	ch := make(chan prometheus.Metric, 128)
	c.emitHealth(ch, func(d *prometheus.Desc, v float64, _ ...string) {
		ch <- prometheus.MustNewConstMetric(d, prometheus.GaugeValue, v)
	}, func(d *prometheus.Desc, v float64, _ ...string) {
		ch <- prometheus.MustNewConstMetric(d, prometheus.CounterValue, v)
	}, snap.Info.Health)
	c.emitStreamer(ch, func(d *prometheus.Desc, v float64, _ ...string) {
		ch <- prometheus.MustNewConstMetric(d, prometheus.GaugeValue, v)
	}, snap.Streamer.Streamer)
	close(ch)

	var sawHDMI bool
	for m := range ch {
		pb := &dto.Metric{}
		if err := m.Write(pb); err != nil {
			t.Fatal(err)
		}
		if pb.GetGauge() != nil && pb.GetGauge().GetValue() == 1 {
			if name := m.Desc().String(); contains(name, "streamer_hdmi_signal") {
				sawHDMI = true
			}
		}
	}
	if !sawHDMI {
		t.Fatal("expected streamer_hdmi_signal metric")
	}
}

func contains(s, sub string) bool {
	return len(sub) <= len(s) && (s == sub || len(s) > 0 && (stringIndex(s, sub) >= 0))
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
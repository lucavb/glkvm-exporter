package compat

import (
	"strings"

	"github.com/lucavb/glkvm-exporter/kvmd"
	"github.com/prometheus/client_golang/prometheus"
)

// EmitOptionalPiKVM writes pikvm_* gauges mirroring upstream export.py naming.
func EmitOptionalPiKVM(ch chan<- prometheus.Metric, snap *kvmd.Snapshot, enabled bool) {
	if !enabled || snap == nil {
		return
	}

	emitATX(ch, snap.ATX)
	emitHealth(ch, snap.Info.Health)
	emitGPIO(ch, snap.GPIO)
}

func emitATX(ch chan<- prometheus.Metric, atx map[string]any) {
	if atx == nil {
		return
	}
	if v, ok := kvmd.Bool(atx["enabled"]); ok {
		ch <- prometheus.MustNewConstMetric(
			desc("pikvm_atx_enabled", "ATX power control enabled on KVM."),
			prometheus.GaugeValue, v,
		)
	}
	leds, ok := kvmd.Map(atx, "leds")
	if ok {
		if v, ok := kvmd.Bool(leds["power"]); ok {
			ch <- prometheus.MustNewConstMetric(
				desc("pikvm_atx_power", "ATX host power LED state."),
				prometheus.GaugeValue, v,
			)
		}
	}
}

func emitHealth(ch chan<- prometheus.Metric, health map[string]any) {
	if health == nil {
		return
	}
	appendTree(ch, health, "pikvm_hw")
}

func emitGPIO(ch chan<- prometheus.Metric, gpio map[string]any) {
	if gpio == nil {
		return
	}
	state, _ := gpio["state"].(map[string]any)
	if state == nil {
		state = gpio
	}
	for _, mode := range []string{"input", "output"} {
		key := mode + "s"
		modes, _ := state[key].(map[string]any)
		if modes == nil {
			continue
		}
		for channel, raw := range modes {
			if strings.HasPrefix(channel, "__") {
				continue
			}
			chState, _ := raw.(map[string]any)
			if chState == nil {
				continue
			}
			if v, ok := kvmd.Bool(chState["online"]); ok {
				name := "pikvm_gpio_" + mode + "_online_" + channel
				ch <- prometheus.MustNewConstMetric(desc(name, "GPIO channel online."), prometheus.GaugeValue, v)
			}
			if v, ok := kvmd.Bool(chState["state"]); ok {
				name := "pikvm_gpio_" + mode + "_state_" + channel
				ch <- prometheus.MustNewConstMetric(desc(name, "GPIO channel state."), prometheus.GaugeValue, v)
			}
		}
	}
}

func appendTree(ch chan<- prometheus.Metric, value any, prefix string) {
	switch v := value.(type) {
	case bool:
		f := 0.0
		if v {
			f = 1
		}
		ch <- prometheus.MustNewConstMetric(desc(prefix, "KVMD hardware gauge."), prometheus.GaugeValue, f)
	case float64:
		ch <- prometheus.MustNewConstMetric(desc(prefix, "KVMD hardware gauge."), prometheus.GaugeValue, v)
	case map[string]any:
		for k, sub := range v {
			if sub == nil {
				continue
			}
			subPrefix := prefix + "_" + k
			if k == "parsed_flags" {
				subPrefix = prefix
			}
			appendTree(ch, sub, subPrefix)
		}
	}
}

func desc(name, help string) *prometheus.Desc {
	return prometheus.NewDesc(name, help, nil, nil)
}
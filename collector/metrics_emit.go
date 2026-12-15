package collector

import (
	"fmt"

	"github.com/lucavb/glkvm-exporter/kvmd"
	"github.com/prometheus/client_golang/prometheus"
)

func (c *Collector) emitHealth(
	ch chan<- prometheus.Metric,
	gauge func(*prometheus.Desc, float64, ...string),
	counter func(*prometheus.Desc, float64, ...string),
	health map[string]any,
) {
	if health == nil {
		return
	}
	if cpu, ok := kvmd.Map(health, "cpu"); ok {
		if p, ok := kvmd.Float(cpu["percent"]); ok {
			gauge(c.hwDescs.cpuRatio, p/100.0)
		}
	}
	if mem, ok := kvmd.Map(health, "mem"); ok {
		if p, ok := kvmd.Float(mem["percent"]); ok {
			gauge(c.hwDescs.memRatio, p/100.0)
		}
		if v, ok := kvmd.Float(mem["total"]); ok {
			gauge(c.hwDescs.memTotal, v)
		}
		if v, ok := kvmd.Float(mem["available"]); ok {
			gauge(c.hwDescs.memAvailable, v)
		}
	}
	if temp, ok := kvmd.Map(health, "temp"); ok {
		if v, ok := kvmd.Float(temp["cpu"]); ok {
			gauge(c.hwDescs.tempCPU, v)
		}
	}
	if net, ok := kvmd.Map(health, "net"); ok {
		if v, ok := kvmd.Float(net["bytes_recv"]); ok {
			counter(c.hwDescs.netRecvTotal, v)
		}
		if v, ok := kvmd.Float(net["bytes_sent"]); ok {
			counter(c.hwDescs.netSentTotal, v)
		}
		if v, ok := kvmd.Float(net["rx_rate"]); ok {
			gauge(c.hwDescs.netRecvRate, v)
		}
		if v, ok := kvmd.Float(net["tx_rate"]); ok {
			gauge(c.hwDescs.netSentRate, v)
		}
	}
}

func (c *Collector) emitStreamer(ch chan<- prometheus.Metric, gauge func(*prometheus.Desc, float64, ...string), st map[string]any) {
	if st == nil {
		gauge(c.streamerDescs.stateAvailable, 0)
		return
	}
	gauge(c.streamerDescs.stateAvailable, 1)

	if hdmi, ok := kvmd.Map(st, "hdmi"); ok {
		if v, ok := kvmd.Bool(hdmi["signal"]); ok {
			gauge(c.streamerDescs.hdmiSignal, v)
		}
		if v, ok := kvmd.Bool(hdmi["out_signal"]); ok {
			gauge(c.streamerDescs.hdmiOutSignal, v)
		}
	}
	if src, ok := kvmd.Map(st, "source"); ok {
		if v, ok := kvmd.Bool(src["online"]); ok {
			gauge(c.streamerDescs.sourceOnline, v)
		}
		if v, ok := kvmd.Float(src["captured_fps"]); ok {
			gauge(c.streamerDescs.capturedFPS, v)
		}
		if res, ok := kvmd.Map(src, "resolution"); ok {
			if v, ok := kvmd.Float(res["width"]); ok {
				gauge(c.streamerDescs.resWidth, v)
			}
			if v, ok := kvmd.Float(res["height"]); ok {
				gauge(c.streamerDescs.resHeight, v)
			}
		}
	}
	if h264, ok := kvmd.Map(st, "h264"); ok {
		if v, ok := kvmd.Bool(h264["online"]); ok {
			gauge(c.streamerDescs.h264Online, v)
		}
		if v, ok := kvmd.Float(h264["fps"]); ok {
			gauge(c.streamerDescs.h264FPS, v)
		}
		if v, ok := kvmd.Float(h264["bitrate"]); ok {
			gauge(c.streamerDescs.h264Bitrate, v)
		}
	}
	if sinks, ok := kvmd.Map(st, "sinks", "h264"); ok {
		if v, ok := kvmd.Bool(sinks["has_clients"]); ok {
			gauge(c.streamerDescs.h264SinkClients, v)
		}
	}
	if stream, ok := kvmd.Map(st, "stream"); ok {
		if v, ok := kvmd.Float(stream["clients"]); ok {
			gauge(c.streamerDescs.streamClients, v)
		}
	}
}

func (c *Collector) emitHID(ch chan<- prometheus.Metric, gauge func(*prometheus.Desc, float64, ...string), hid map[string]any) {
	if hid == nil {
		return
	}
	if v, ok := kvmd.Bool(hid["online"]); ok {
		gauge(c.subDescs.hidOnline, v)
	}
	if v, ok := kvmd.Bool(hid["busy"]); ok {
		gauge(c.subDescs.hidBusy, v)
	}
	if j, ok := kvmd.Map(hid, "jiggler"); ok {
		if v, ok := kvmd.Bool(j["active"]); ok {
			gauge(c.subDescs.hidJigglerActive, v)
		}
	}
	if k, ok := kvmd.Map(hid, "keyboard"); ok {
		if v, ok := kvmd.Bool(k["online"]); ok {
			gauge(c.subDescs.kbdOnline, v)
		}
	}
	if m, ok := kvmd.Map(hid, "mouse"); ok {
		if v, ok := kvmd.Bool(m["online"]); ok {
			gauge(c.subDescs.mouseOnline, v)
		}
	}
}

func (c *Collector) emitATX(ch chan<- prometheus.Metric, gauge func(*prometheus.Desc, float64, ...string), atx map[string]any) {
	if atx == nil {
		return
	}
	if v, ok := kvmd.Bool(atx["enabled"]); ok {
		gauge(c.subDescs.atxEnabled, v)
	}
	if leds, ok := kvmd.Map(atx, "leds"); ok {
		if v, ok := kvmd.Bool(leds["power"]); ok {
			gauge(c.subDescs.atxPowerLED, v)
		}
		if v, ok := kvmd.Bool(leds["hdd"]); ok {
			gauge(c.subDescs.atxHDDLED, v)
		}
	}
}

func (c *Collector) emitMSD(ch chan<- prometheus.Metric, gauge func(*prometheus.Desc, float64, ...string), msd map[string]any) {
	if msd == nil {
		return
	}
	if v, ok := kvmd.Bool(msd["enabled"]); ok {
		gauge(c.subDescs.msdEnabled, v)
	}
	if v, ok := kvmd.Bool(msd["online"]); ok {
		gauge(c.subDescs.msdOnline, v)
	}
	if storage, ok := kvmd.Map(msd, "storage", "parts"); ok {
		if part, ok := storage[""].(map[string]any); ok {
			if v, ok := kvmd.Float(part["free"]); ok {
				gauge(c.subDescs.msdStorageFree, v)
			}
		}
		// empty key may unmarshal oddly; try first writable part
		if _, ok := storage[""]; !ok {
			for _, raw := range storage {
				part, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				if v, ok := kvmd.Float(part["free"]); ok {
					gauge(c.subDescs.msdStorageFree, v)
					break
				}
			}
		}
	}
}

func (c *Collector) emitGPIO(ch chan<- prometheus.Metric, gauge func(*prometheus.Desc, float64, ...string), gpio map[string]any) {
	if gpio == nil {
		return
	}
	state, _ := gpio["state"].(map[string]any)
	if state == nil {
		state = gpio
	}
	for _, mode := range []string{"input", "output"} {
		modes, _ := state[mode+"s"].(map[string]any)
		if modes == nil {
			continue
		}
		for channel, raw := range modes {
			if len(channel) > 2 && channel[:2] == "__" {
				continue
			}
			chState, _ := raw.(map[string]any)
			if chState == nil {
				continue
			}
			if v, ok := kvmd.Bool(chState["online"]); ok {
				gauge(c.subDescs.gpioOnline, v, channel, mode)
			}
			if v, ok := kvmd.Bool(chState["state"]); ok {
				gauge(c.subDescs.gpioState, v, channel, mode)
			}
		}
	}
}

func kvmdVersionString(system map[string]any) string {
	if system == nil {
		return ""
	}
	kvmdMap, ok := system["kvmd"].(map[string]any)
	if !ok {
		return ""
	}
	switch v := kvmdMap["version"].(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%g", v)
	default:
		return ""
	}
}

func (s streamerDescs) slice() []*prometheus.Desc {
	return []*prometheus.Desc{
		s.hdmiSignal, s.hdmiOutSignal, s.sourceOnline, s.capturedFPS,
		s.h264Online, s.h264FPS, s.h264Bitrate,
		s.resWidth, s.resHeight, s.h264SinkClients, s.streamClients, s.stateAvailable,
	}
}

func (h hwDescs) slice() []*prometheus.Desc {
	return []*prometheus.Desc{
		h.cpuRatio, h.memRatio, h.memTotal, h.memAvailable, h.tempCPU,
		h.netRecvTotal, h.netSentTotal, h.netRecvRate, h.netSentRate,
	}
}

func (d subDescs) slice() []*prometheus.Desc {
	return []*prometheus.Desc{
		d.hidOnline, d.hidBusy, d.hidJigglerActive, d.kbdOnline, d.mouseOnline,
		d.atxEnabled, d.atxPowerLED, d.atxHDDLED,
		d.msdEnabled, d.msdOnline, d.msdStorageFree,
		d.gpioOnline, d.gpioState,
	}
}
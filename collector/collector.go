// Package collector implements prometheus.Collector for GLKVM / KVMD.
package collector

import (
	"context"
	"log/slog"
	"time"

	"github.com/lucavb/glkvm-exporter/compat"
	"github.com/lucavb/glkvm-exporter/config"
	"github.com/lucavb/glkvm-exporter/kvmd"
	"github.com/prometheus/client_golang/prometheus"
)

const namespace = "glkvm"

// Collector scrapes KVMD each time Prometheus collects.
type Collector struct {
	client *kvmd.Client
	cfg    *config.Config
	logger *slog.Logger

	kvmURL string

	onlineDesc     *prometheus.Desc
	scrapeDurDesc  *prometheus.Desc
	deviceInfoDesc *prometheus.Desc

	streamerDescs streamerDescs
	hwDescs       hwDescs
	subDescs      subDescs
}

type streamerDescs struct {
	hdmiSignal, hdmiOutSignal, sourceOnline, capturedFPS *prometheus.Desc
	h264Online, h264FPS, h264Bitrate                      *prometheus.Desc
	resWidth, resHeight                                   *prometheus.Desc
	h264SinkClients, streamClients, stateAvailable        *prometheus.Desc
}

type hwDescs struct {
	cpuRatio, memRatio                         *prometheus.Desc
	memTotal, memAvailable                     *prometheus.Desc
	tempCPU                                    *prometheus.Desc
	netRecvTotal, netSentTotal                 *prometheus.Desc
	netRecvRate, netSentRate                   *prometheus.Desc
}

type subDescs struct {
	hidOnline, hidBusy, hidJigglerActive       *prometheus.Desc
	kbdOnline, mouseOnline                     *prometheus.Desc
	atxEnabled, atxPowerLED, atxHDDLED         *prometheus.Desc
	msdEnabled, msdOnline, msdStorageFree      *prometheus.Desc
	gpioOnline, gpioState                     *prometheus.Desc
}

// New registers a Collector on reg.
func New(reg prometheus.Registerer, client *kvmd.Client, cfg *config.Config, logger *slog.Logger) *Collector {
	constLabels := prometheus.Labels{"kvm_url": cfg.KVMURL}
	nd := func(name, help string, labels ...string) *prometheus.Desc {
		return prometheus.NewDesc(prometheus.BuildFQName(namespace, "", name), help, labels, constLabels)
	}

	c := &Collector{
		client: client,
		cfg:    cfg,
		logger: logger,
		kvmURL: cfg.KVMURL,
		onlineDesc: nd("online", "1 if the last KVMD collect succeeded."),
		scrapeDurDesc: nd("scrape_duration_seconds", "Duration of the last KVMD collect in seconds."),
		deviceInfoDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "", "device_info"),
			"GLKVM device identity (value is always 1).",
			[]string{"model", "firmware", "kvmd_version"},
			constLabels,
		),
		streamerDescs: streamerDescs{
			hdmiSignal: nd("streamer_hdmi_signal", "1 if HDMI capture sees a host signal (result.streamer.hdmi.signal)."),
			hdmiOutSignal: nd("streamer_hdmi_out_signal", "HDMI out signal flag from streamer state."),
			sourceOnline: nd("streamer_source_online", "1 if ustreamer capture pipeline is online."),
			capturedFPS: nd("streamer_source_captured_fps", "HDMI captured frames per second."),
			h264Online: nd("streamer_h264_online", "1 if H.264 encoder is online."),
			h264FPS: nd("streamer_h264_fps", "H.264 encoder output FPS."),
			h264Bitrate: nd("streamer_h264_bitrate_kilobits_per_second", "Configured H.264 bitrate in kbit/s."),
			resWidth: nd("streamer_resolution_width", "Captured video width in pixels."),
			resHeight: nd("streamer_resolution_height", "Captured video height in pixels."),
			h264SinkClients: nd("streamer_h264_sink_clients", "1 if the H.264 sink has clients."),
			streamClients: nd("streamer_stream_clients", "Number of stream clients."),
			stateAvailable: nd("streamer_state_available", "1 if result.streamer was non-null."),
		},
		hwDescs: hwDescs{
			cpuRatio: nd("hw_cpu_utilization_ratio", "KVMD appliance CPU utilization ratio 0..1."),
			memRatio: nd("hw_memory_utilization_ratio", "KVMD appliance memory utilization ratio 0..1."),
			memTotal: nd("hw_memory_total_bytes", "KVMD appliance total memory bytes."),
			memAvailable: nd("hw_memory_available_bytes", "KVMD appliance available memory bytes."),
			tempCPU: nd("hw_temperature_cpu_celsius", "KVMD appliance CPU temperature Celsius."),
			netRecvTotal: nd("hw_network_receive_bytes_total", "Cumulative bytes received on KVM (non-loopback)."),
			netSentTotal: nd("hw_network_transmit_bytes_total", "Cumulative bytes sent on KVM (non-loopback)."),
			netRecvRate: nd("hw_network_receive_bytes_per_second", "Receive throughput bytes per second."),
			netSentRate: nd("hw_network_transmit_bytes_per_second", "Transmit throughput bytes per second."),
		},
		subDescs: subDescs{
			hidOnline: nd("hid_online", "1 if HID subsystem is online."),
			hidBusy: nd("hid_busy", "1 if HID is busy."),
			hidJigglerActive: nd("hid_jiggler_active", "1 if mouse jiggler is active."),
			kbdOnline: nd("hid_keyboard_online", "1 if keyboard is online."),
			mouseOnline: nd("hid_mouse_online", "1 if mouse is online."),
			atxEnabled: nd("atx_enabled", "1 if ATX control is enabled."),
			atxPowerLED: nd("atx_power_led", "1 if ATX power LED is on."),
			atxHDDLED: nd("atx_hdd_led", "1 if ATX HDD LED is on."),
			msdEnabled: nd("msd_enabled", "1 if mass-storage gadget is enabled."),
			msdOnline: nd("msd_online", "1 if MSD is online on the host."),
			msdStorageFree: nd("msd_storage_free_bytes", "Free bytes on MSD storage partition."),
			gpioOnline: nd("gpio_online", "GPIO channel online.", "channel", "mode"),
			gpioState: nd("gpio_state", "GPIO channel logical state.", "channel", "mode"),
		},
	}
	reg.MustRegister(c)
	return c
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.onlineDesc
	ch <- c.scrapeDurDesc
	ch <- c.deviceInfoDesc
	for _, d := range c.streamerDescs.slice() {
		ch <- d
	}
	for _, d := range c.hwDescs.slice() {
		ch <- d
	}
	for _, d := range c.subDescs.slice() {
		ch <- d
	}
}

// Collect implements prometheus.Collector.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.KVMTimeout)
	defer cancel()

	gauge := func(desc *prometheus.Desc, v float64, labels ...string) {
		ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, v, labels...)
	}
	counter := func(desc *prometheus.Desc, v float64, labels ...string) {
		ch <- prometheus.MustNewConstMetric(desc, prometheus.CounterValue, v, labels...)
	}

	snap, err := c.client.Collect(ctx)
	dur := time.Since(start).Seconds()
	gauge(c.scrapeDurDesc, dur)

	if err != nil {
		c.logger.Warn("kvmd collect failed", "error", err)
		gauge(c.onlineDesc, 0)
		return
	}

	gauge(c.onlineDesc, 1)

	kvmdVer := kvmdVersionString(snap.Info.System)
	ch <- prometheus.MustNewConstMetric(c.deviceInfoDesc, prometheus.GaugeValue, 1,
		snap.Version.Model, snap.Version.Version, kvmdVer)

	c.emitHealth(ch, gauge, counter, snap.Info.Health)
	c.emitStreamer(ch, gauge, snap.Streamer.Streamer)
	c.emitHID(ch, gauge, snap.HID)
	c.emitATX(ch, gauge, snap.ATX)
	c.emitMSD(ch, gauge, snap.MSD)
	c.emitGPIO(ch, gauge, snap.GPIO)
	compat.EmitOptionalPiKVM(ch, snap, c.cfg.CompatPiKVMNames)
}
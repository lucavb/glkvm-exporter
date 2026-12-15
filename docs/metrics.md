# Metrics reference

All device metrics include constant label `kvm_url` (the `--kvm.url` target).

## Reachability

| Metric | Type | Description |
|--------|------|-------------|
| `glkvm_online` | gauge | `1` if the last KVMD collect succeeded (login + all subsystem GETs). |
| `glkvm_scrape_duration_seconds` | gauge | Wall time of the last collect in seconds. |

## Device info

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `glkvm_device_info` | gauge | `model`, `firmware`, `kvmd_version` | Always `1`; identity from `/api/upgrade/version` and `/api/info`. |

## Streamer / video

| Metric | Type | KVMD source |
|--------|------|-------------|
| `glkvm_streamer_state_available` | gauge | `result.streamer != null` |
| `glkvm_streamer_hdmi_signal` | gauge | `result.streamer.hdmi.signal` |
| `glkvm_streamer_hdmi_out_signal` | gauge | `result.streamer.hdmi.out_signal` |
| `glkvm_streamer_source_online` | gauge | `result.streamer.source.online` |
| `glkvm_streamer_source_captured_fps` | gauge | `result.streamer.source.captured_fps` |
| `glkvm_streamer_resolution_width` | gauge | `result.streamer.source.resolution.width` |
| `glkvm_streamer_resolution_height` | gauge | `result.streamer.source.resolution.height` |
| `glkvm_streamer_h264_online` | gauge | `result.streamer.h264.online` |
| `glkvm_streamer_h264_fps` | gauge | `result.streamer.h264.fps` |
| `glkvm_streamer_h264_bitrate_kilobits_per_second` | gauge | `result.streamer.h264.bitrate` (kbit/s) |
| `glkvm_streamer_h264_sink_clients` | gauge | `result.streamer.sinks.h264.has_clients` |
| `glkvm_streamer_stream_clients` | gauge | `result.streamer.stream.clients` |

**Alerts (examples):**

```promql
glkvm_streamer_hdmi_signal{kvm_url="https://kvm.example"} == 0
glkvm_streamer_source_online{kvm_url="https://kvm.example"} == 0
```

## KVM hardware (`/api/info` health)

| Metric | Type | Description |
|--------|------|-------------|
| `glkvm_hw_cpu_utilization_ratio` | gauge | CPU percent / 100 |
| `glkvm_hw_memory_utilization_ratio` | gauge | Memory percent / 100 |
| `glkvm_hw_memory_total_bytes` | gauge | Total RAM |
| `glkvm_hw_memory_available_bytes` | gauge | Available RAM |
| `glkvm_hw_temperature_cpu_celsius` | gauge | CPU temperature |
| `glkvm_hw_network_receive_bytes_total` | counter | Cumulative RX bytes |
| `glkvm_hw_network_transmit_bytes_total` | counter | Cumulative TX bytes |
| `glkvm_hw_network_receive_bytes_per_second` | gauge | RX rate (B/s) |
| `glkvm_hw_network_transmit_bytes_per_second` | gauge | TX rate (B/s) |

## HID / ATX / MSD / GPIO

See collector help strings in `/metrics` output. GPIO metrics use labels `channel` and `mode` (`input` or `output`).

## Optional PiKVM-compatible names

With `--compat-pikvm-names`, the exporter also emits `pikvm_atx_*`, `pikvm_hw_*`, and `pikvm_gpio_*` gauges mirroring the (broken) native `/api/export/prometheus/metrics` layout.

## Native KVMD export

GL.iNet firmware exposes `/api/export/prometheus/metrics`, but on current RM1PE / RM10 firmware it returns HTTP 500 due to a fan submanager `KeyError` — see [gl-inet/glkvm#177](https://github.com/gl-inet/glkvm/issues/177). Use this exporter instead.
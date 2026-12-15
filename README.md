# glkvm-exporter

Prometheus exporter for [GL.iNet GLKVM](https://www.gl-inet.com/) devices (KVMD / PiKVM-compatible API). One exporter process per KVM; scrapes JSON HTTP APIs and exposes gauges for hardware health, streamer/video pipeline state, HID, ATX, MSD, and GPIO.

Native firmware endpoint `GET /api/export/prometheus/metrics` is broken on current GL hardware ([#177](https://github.com/gl-inet/glkvm/issues/177)). This sidecar replaces it and adds **streamer / HDMI signal** metrics the native export never had.

Default listen port: **9236** ([Prometheus exporter port conventions](https://github.com/prometheus/prometheus/wiki/Default-port-allocations) — register when publishing).

## Quick start

```bash
export GLKVM_URL="https://kvm.example"
export GLKVM_PASSWORD="your-admin-password"

go run . \
  --kvm.url="$GLKVM_URL" \
  --kvm.password="$GLKVM_PASSWORD"
```

Open `http://localhost:9236/metrics`.

### Flags and environment

| Flag | Env | Default | Description |
|------|-----|---------|-------------|
| `--kvm.url` | `GLKVM_URL` | *(required)* | KVMD base URL |
| `--kvm.user` | `GLKVM_USER` | `admin` | Login user |
| `--kvm.password` | `GLKVM_PASSWORD` | *(required)* | Password |
| `--kvm.password-file` | `GLKVM_PASSWORD_FILE` | | Secret file (overrides password) |
| `--kvm.timeout` | `GLKVM_TIMEOUT` | `8s` | Per-collect deadline (keep below Prometheus `scrape_timeout`) |
| `--kvm.insecure-skip-verify` | `GLKVM_INSECURE_SKIP_VERIFY` | `true` | TLS skip-verify (Tailscale / self-signed) |
| `--kvm.auth` | `GLKVM_AUTH` | `token` | `token` or `basic` |
| `--web.listen-address` | `GLKVM_LISTEN_ADDR` | `:9236` | HTTP listen address |
| `--web.telemetry-path` | `GLKVM_TELEMETRY_PATH` | `/metrics` | Metrics path |
| `--compat-pikvm-names` | `GLKVM_COMPAT_PIKVM_NAMES` | `false` | Also emit `pikvm_*` gauges |
| `--log-level` | `GLKVM_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `--log-format` | `GLKVM_LOG_FORMAT` | `text` | `text` or `json` |

## Prometheus

Scrape **this exporter**, not the KVM directly:

```yaml
scrape_configs:
  - job_name: glkvm
    scrape_interval: 30s
    scrape_timeout: 10s
    static_configs:
      - targets: ["glkvm-exporter:9236"]
        labels:
          kvm: berzdorf-rm1pe
```

Video / host signal alerts:

```yaml
- alert: GlkvmNoHdmiSignal
  expr: glkvm_streamer_hdmi_signal == 0
  for: 2m
```

Metric catalog: [docs/metrics.md](docs/metrics.md).

## Docker

```bash
docker build -t glkvm-exporter .
docker run --rm -p 9236:9236 \
  -e GLKVM_URL -e GLKVM_PASSWORD \
  glkvm-exporter
```

With a password file (no secret in env):

```bash
docker run --rm -p 9236:9236 \
  -e GLKVM_URL="https://kvm.example" \
  -e GLKVM_PASSWORD_FILE=/run/secrets/kvm-password \
  -v "$(pwd)/kvm-password:/run/secrets/kvm-password:ro" \
  glkvm-exporter
```

## Kubernetes

Mount an admin password `Secret` and point the exporter at it (overrides `--kvm.password` / `GLKVM_PASSWORD`):

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: glkvm-exporter
spec:
  replicas: 1
  selector:
    matchLabels:
      app: glkvm-exporter
  template:
    metadata:
      labels:
        app: glkvm-exporter
    spec:
      containers:
        - name: exporter
          image: ghcr.io/lucavb/glkvm-exporter:latest
          args:
            - --kvm.url=https://glinet-kvm.example
            - --kvm.password-file=/run/secrets/kvm-admin/password
          env:
            - name: GLKVM_LOG_FORMAT
              value: json
          ports:
            - name: metrics
              containerPort: 9236
          volumeMounts:
            - name: kvm-admin-password
              mountPath: /run/secrets/kvm-admin
              readOnly: true
          readinessProbe:
            httpGet:
              path: /health
              port: metrics
      volumes:
        - name: kvm-admin-password
          secret:
            secretName: glkvm-admin-password
            items:
              - key: password
                path: password
```

Equivalent env-only wiring: `GLKVM_PASSWORD_FILE=/run/secrets/kvm-admin/password` (no extra flag needed).

## Development

```bash
go test ./...
```

## License

MIT — see [LICENSE](LICENSE).
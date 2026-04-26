# 📊 Prometheus Metrics with Go + VictoriaMetrics + Grafana

A hands-on learning project demonstrating how to instrument a Go HTTP server with Prometheus metrics, scrape them using VictoriaMetrics, and visualize them in Grafana dashboards.

---

## 🧱 Stack

| Tool | Purpose |
|------|---------|
| **Go** | HTTP server with custom metrics |
| **Prometheus Client (Go)** | Instrumentation library |
| **VictoriaMetrics** | Metrics storage & scraping (Prometheus-compatible) |
| **Grafana** | Visualization & dashboards |
| **Docker Compose** | Orchestrates all services |

---

## 📐 Architecture

```
┌─────────────────┐        scrapes /metrics        ┌──────────────────────┐
│   Go HTTP App   │ ◄─────────────────────────────  │   VictoriaMetrics    │
│  :8080          │                                  │   :8428 / :9090      │
│                 │                                  └──────────┬───────────┘
│  /hello         │                                             │
│  /order         │                                             │ queries
│  /health        │                                             ▼
│  /metrics       │                                  ┌──────────────────────┐
└─────────────────┘                                  │       Grafana        │
                                                     │       :3000          │
                                                     └──────────────────────┘
```

---

## 📦 Metrics Implemented

### Counter
```go
http_requests_total{method, endpoint, status}
```
Tracks total HTTP requests — broken down by method, path, and status code.

### Gauge
```go
active_connections
```
Tracks how many requests are currently being processed (goes up and down).

### Histogram
```go
http_request_duration_seconds{method, endpoint}
```
Measures request latency distribution across configurable buckets.

### Summary
```go
http_request_size_bytes{endpoint}
```
Tracks request sizes with pre-computed quantiles (p50, p90, p99).

---

## 🚀 Getting Started

### Prerequisites
- Docker & Docker Compose
- Go 1.23+ (for local development)

### Run with Docker Compose
```bash
git clone https://github.com/YOUR_USERNAME/prometheus-metrics-go.git
cd prometheus-metrics-go

docker-compose up --build
```

### Services
| Service | URL |
|---------|-----|
| Go App | http://localhost:8080 |
| Metrics endpoint | http://localhost:8080/metrics |
| VictoriaMetrics | http://localhost:8428 |
| Grafana | http://localhost:3000 |

Grafana default login: `admin / admin`

---

## 🔥 Load Simulator

The app includes a built-in load simulator that automatically generates traffic to all endpoints every 200ms–1s. This means **Grafana will show live data immediately** after startup — no manual curl needed.

To generate manual traffic:
```bash
curl http://localhost:8080/hello
curl http://localhost:8080/order
curl http://localhost:8080/health
```

---

## 📊 Grafana Queries (PromQL)

Once Grafana is up with VictoriaMetrics as datasource, use these in **Explore** or dashboards:

```promql
# Total request rate (per second)
rate(http_requests_total[1m])

# Request rate by endpoint
rate(http_requests_total[1m]) by (endpoint)

# Error rate (5xx)
rate(http_requests_total{status="500"}[1m])

# Active connections (live gauge)
active_connections

# 95th percentile latency
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[1m]))

# 50th percentile (median) latency
histogram_quantile(0.50, rate(http_request_duration_seconds_bucket[1m]))

# Average request duration
rate(http_request_duration_seconds_sum[1m]) / rate(http_request_duration_seconds_count[1m])
```

---

## 🗂 Project Structure

```
.
├── main.go               # Go HTTP server with metrics instrumentation
├── Dockerfile            # Multi-stage build for Go app
├── docker-compose.yml    # Orchestrates app + VictoriaMetrics + Grafana
├── prometheus.yml        # Scrape config for VictoriaMetrics
└── README.md
```

---

## 💡 Key Learnings

- **Counter** — use for things that only go up (requests, errors, bytes sent)
- **Gauge** — use for things that go up AND down (active connections, queue depth, memory)
- **Histogram** — use when you need percentiles AND you control the buckets server-side
- **Summary** — use when you need percentiles but want client-side computation (less flexible for aggregation)
- **rate()** — always use `rate()` on counters in Grafana, never raw counter values
- **histogram_quantile()** — use with `rate()` on `_bucket` metric for latency percentiles

---

## 📚 References

- [Prometheus Go Client](https://github.com/prometheus/client_golang)
- [VictoriaMetrics Docs](https://docs.victoriametrics.com)
- [Grafana Docs](https://grafana.com/docs/)
- [PromQL Cheatsheet](https://promlabs.com/promql-cheat-sheet/)
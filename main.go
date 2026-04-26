package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// --- Define your custom metrics ---
var (
	// Counter: monotonically increasing (e.g. total requests)
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests received",
		},
		[]string{"method", "endpoint", "status"},
	)

	// Gauge: can go up and down (e.g. active connections, queue size)
	activeConnections = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_connections",
			Help: "Current number of active connections",
		},
	)

	// Histogram: measures distributions (e.g. request latency)
	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency distribution",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// Summary: similar to Histogram but calculates quantiles client-side
	requestSize = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name:       "http_request_size_bytes",
			Help:       "HTTP request size in bytes",
			Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
		},
		[]string{"endpoint"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(activeConnections)
	prometheus.MustRegister(requestDuration)
	prometheus.MustRegister(requestSize)
}

// --- Middleware to auto-instrument HTTP handlers ---
func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		activeConnections.Inc()
		defer activeConnections.Dec()

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)

		duration := time.Since(start).Seconds()
		status := fmt.Sprintf("%d", rw.statusCode)
		httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, status).Inc()
		requestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		requestSize.WithLabelValues(r.URL.Path).Observe(float64(r.ContentLength))
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// --- Application handlers ---
func helloHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
	fmt.Fprintln(w, "Hello, World!")
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(time.Duration(rand.Intn(300)) * time.Millisecond)
	// Randomly simulate errors (20% chance)
	if rand.Intn(5) == 0 {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, "Order processed!")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome! Available routes: /hello, /order, /health, /metrics")
}

// --- Load Simulator: auto-generates traffic in background ---
func startLoadSimulator() {
	endpoints := []string{
		"http://localhost:8080/hello",
		"http://localhost:8080/order",
		"http://localhost:8080/health",
	}

	client := &http.Client{Timeout: 5 * time.Second}

	go func() {
		log.Println("🚀 Load simulator started — generating traffic every 500ms")
		for {
			url := endpoints[rand.Intn(len(endpoints))]
			resp, err := client.Get(url)
			if err == nil {
				resp.Body.Close()
			}
			// Random interval between 200ms - 1s
			time.Sleep(time.Duration(200+rand.Intn(800)) * time.Millisecond)
		}
	}()
}

func main() {
	mux := http.NewServeMux()

	mux.Handle("/", metricsMiddleware(http.HandlerFunc(homeHandler)))
	mux.Handle("/hello", metricsMiddleware(http.HandlerFunc(helloHandler)))
	mux.Handle("/order", metricsMiddleware(http.HandlerFunc(orderHandler)))
	mux.Handle("/health", metricsMiddleware(http.HandlerFunc(healthHandler)))
	mux.Handle("/metrics", promhttp.Handler())

	// Start background load simulator
	startLoadSimulator()

	log.Println("Server starting on :8080")
	log.Println("Metrics available at: http://localhost:8080/metrics")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

package metrics

import (
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	ConnectionsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "lb_connections_total",
			Help: "Total number of connections handled by the load balancer.",
		},
		[]string{"status"},
	)

	ActiveConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "lb_active_connections",
			Help: "Number of currently active proxy connections.",
		},
	)

	ConnectionDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "lb_connection_duration_seconds",
			Help:    "A histogram of the TCP connection durations.",
			Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
	)

	BackendDialDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "lb_backend_dial_duration_seconds",
			Help:    "A histogram of backend connection dial durations.",
			Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"backend_url"},
	)

	BackendHealth = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "lb_backend_health",
			Help: "Backend health status (1 = healthy, 0 = unhealthy).",
		},
		[]string{"backend_url"},
	)
)

func StartMetricsServer(addr string) {
	http.Handle("/metrics", promhttp.Handler())
	log.Printf("Metrics server starting on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Failed to start metrics server: %v", err)
	}
}

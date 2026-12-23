package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requestsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "mock_http_requests_total",
		Help: "Total number of requests served by this instance.",
	})
	inflight = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "mock_http_inflight_requests",
		Help: "Number of requests currently being served by this instance.",
	})
	duration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "mock_http_request_duration_seconds",
		Help:    "Request latency of this instance.",
		Buckets: prometheus.DefBuckets,
	})
)

type response struct {
	Instance      string `json:"instance"`
	Delay         string `json:"delay"`
	Client        string `json:"client"`
	XForwardedFor string `json:"x_forwarded_for,omitempty"`
}

func main() {
	instance := os.Getenv("INSTANCE_NAME")
	if instance == "" {
		instance, _ = os.Hostname()
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var delay time.Duration
	if v := os.Getenv("DELAY"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Fatalf("invalid DELAY %q: %v", v, err)
		}
		delay = d
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		inflight.Inc()
		defer func() {
			inflight.Dec()
			requestsTotal.Inc()
			duration.Observe(time.Since(start).Seconds())
		}()

		time.Sleep(delay)

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Instance", instance)
		_ = json.NewEncoder(w).Encode(response{
			Instance:      instance,
			Delay:         delay.String(),
			Client:        r.RemoteAddr,
			XForwardedFor: r.Header.Get("X-Forwarded-For"),
		})
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.Handle("GET /metrics", promhttp.Handler())

	log.Printf("mockserver %s listening on :%s (delay=%s)", instance, port, delay)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

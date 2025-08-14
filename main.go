package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// TCPulseResult represents the result of a TCPulse measurement parsed from JSON.
type TCPulseResult struct {
	Peer    string  `json:"peer"`
	LatMax  float64 `json:"latency_max_us"`
	LatMin  float64 `json:"latency_min_us"`
	LatMean float64 `json:"latency_mean_us"`
	Lat90p  float64 `json:"latency_90p_us"`
	Lat95p  float64 `json:"latency_95p_us"`
	Lat99p  float64 `json:"latency_99p_us"`
	Rate    float64 `json:"rate_per_sec"`
}

// JSONファイルのパス
const jsonPath = "/var/lib/tcpulse/tcpulse-output.json"

// Prometheusメトリクス定義
var (
	latencyMax = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tcpulse_latency_max_usec",
			Help: "Maximum latency (µs)",
		},
		[]string{"peer"},
	)
	latencyMin = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tcpulse_latency_min_usec",
			Help: "Minimum latency (µs)",
		},
		[]string{"peer"},
	)
	latencyMean = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tcpulse_latency_mean_usec",
			Help: "Mean latency (µs)",
		},
		[]string{"peer"},
	)
	latency90p = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tcpulse_latency_90p_usec",
			Help: "90th percentile latency (µs)",
		},
		[]string{"peer"},
	)
	latency95p = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tcpulse_latency_95p_usec",
			Help: "95th percentile latency (µs)",
		},
		[]string{"peer"},
	)
	latency99p = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tcpulse_latency_99p_usec",
			Help: "99th percentile latency (µs)",
		},
		[]string{"peer"},
	)
	ratePerSec = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tcpulse_rate_per_sec",
			Help: "Response rate per second",
		},
		[]string{"peer"},
	)
)

func init() {
	prometheus.MustRegister(latencyMax, latencyMin, latencyMean, latency90p, latency95p, latency99p, ratePerSec)
}

// JSON Lines を読み込んでメトリクス更新
func updateMetricsFromFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		var r TCPulseResult
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			log.Printf("Skipping invalid line: %v", err)
			continue
		}
		labels := prometheus.Labels{"peer": r.Peer}
		latencyMax.With(labels).Set(r.LatMax)
		latencyMin.With(labels).Set(r.LatMin)
		latencyMean.With(labels).Set(r.LatMean)
		latency90p.With(labels).Set(r.Lat90p)
		latency95p.With(labels).Set(r.Lat95p)
		latency99p.With(labels).Set(r.Lat99p)
		ratePerSec.With(labels).Set(r.Rate)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading lines: %w", err)
	}
	return nil
}

func main() {
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if err := updateMetricsFromFile(jsonPath); err != nil {
			log.Printf("Error updating metrics: %v", err)
		}
		promhttp.Handler().ServeHTTP(w, r)
	})

	log.Println("tcpulse exporter running on :9108/metrics")
	log.Fatal(http.ListenAndServe(":9108", nil))
}

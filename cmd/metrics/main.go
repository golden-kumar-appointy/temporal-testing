package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"slo/internal/metrics"
	"slo/pkg/config"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	PORT = ":3005"
)

func init() {
	// Register metrics with Prometheus
	prometheus.MustRegister(metrics.SloGauge)
	prometheus.MustRegister(metrics.SuccessfulWorkflowsGauge)
	prometheus.MustRegister(metrics.TotalWorkflowsGauge)
	prometheus.MustRegister(metrics.SloQueryTime)
}

func main() {
	// Create Elasticsearch client
	esCfg := elasticsearch.Config{
		Addresses: []string{config.ElasticsearchURL},
	}
	esClient, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		log.Fatalf("Error creating Elasticsearch client: %s", err)
	}

	// Verify Elasticsearch connection
	res, err := esClient.Info()
	if err != nil {
		log.Fatalf("Error getting Elasticsearch info: %s", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		log.Fatalf("Error: Elasticsearch returned error: %s", res.Status())
	}
	log.Println("Successfully connected to Elasticsearch")

	// Start HTTP server for Prometheus metrics endpoint
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("Prometheus metrics server listening on", PORT)
		if err := http.ListenAndServe(PORT, nil); err != nil {
			log.Fatalln("Failed to start metrics server", err)
		}
	}()

	// Run SLO calculation periodically
	ticker := time.NewTicker(config.PrometheusScrapeTime)
	defer ticker.Stop()

	// Run immediately on startup
	if err := metrics.GetSLO(context.Background(), esClient, config.TemporalVisibilityIndex); err != nil {
		log.Println("Error calculating SLO:", err)
	}

	flag := true
	// Then run on ticker
	for range ticker.C {
		if !flag {
			continue
		}
		flag = false
		start := time.Now()
		if err := metrics.GetSLO(context.Background(), esClient, config.TemporalVisibilityIndex); err != nil {
			log.Println("Error calculating SLO:", err)
		}
		log.Printf("SLO calculation took %s", time.Since(start))
		flag = true
	}
}

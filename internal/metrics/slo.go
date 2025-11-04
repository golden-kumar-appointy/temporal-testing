package metrics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"slo/pkg/config"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/prometheus/client_golang/prometheus"
)

// SLO Definition: % of successful workflow executions completed within X time in the last Y time > 99.5%
// X = 1 hour (workflow must complete within 1 hour of starting)
// Y = 28 days (look back period)

var (
	SloGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "temporal_slo_percentage",
		Help: "Percentage of successful workflow executions completed within " + config.Numerator.String(),
	})

	SloQueryTime = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "temporal_slo_query_time",
		Help: "Time taken to execute Elasticsearch query",
	})

	SuccessfulWorkflowsGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "temporal_slo_successful_workflows",
		Help: "Number of successful workflows completed within " + config.Numerator.String() + " in the last " + config.Denominator.String(),
	})

	TotalWorkflowsGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "temporal_slo_total_workflows",
		Help: "Total number of completed workflows started in the last " + config.Denominator.String(),
	})
)

// ElasticsearchAggResponse represents the ES aggregation response
type ElasticsearchAggResponse struct {
	Aggregations struct {
		CompletedWithinSLO struct {
			DocCount int `json:"doc_count"`
		} `json:"completed_within_slo"`
		TotalCompleted struct {
			DocCount int `json:"doc_count"`
		} `json:"total_completed"`
	} `json:"aggregations"`
}

// GetSLO calculates the SLO by querying Elasticsearch with aggregations
// This uses server-side filtering and aggregation for optimal performance
func GetSLO(ctx context.Context, esClient *elasticsearch.Client, indexName string) error {
	// Build aggregation query
	start := time.Now()
	query := buildElasticsearchAggQuery()

	// Execute search with aggregations
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return fmt.Errorf("error encoding query: %w", err)
	}

	res, err := esClient.Search(
		esClient.Search.WithContext(ctx),
		esClient.Search.WithIndex(indexName),
		esClient.Search.WithBody(&buf),
		esClient.Search.WithSize(0), // We only need aggregations, not documents
	)
	if err != nil {
		return fmt.Errorf("error executing search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		bodyBytes, _ := io.ReadAll(res.Body)
		return fmt.Errorf("elasticsearch error: %s - %s", res.Status(), string(bodyBytes))
	}

	// Parse response
	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %w", err)
	}

	var esResp ElasticsearchAggResponse
	if err := json.Unmarshal(bodyBytes, &esResp); err != nil {
		return fmt.Errorf("error decoding response: %w", err)
	}

	// Extract counts from aggregations
	numeratorCount := esResp.Aggregations.CompletedWithinSLO.DocCount
	denominatorCount := esResp.Aggregations.TotalCompleted.DocCount

	// Calculate SLO
	var slo float64
	if denominatorCount > 0 {
		slo = (float64(numeratorCount) / float64(denominatorCount)) * 100
	}

	fmt.Printf("SLO Calculation:\n")
	fmt.Printf("  Workflows completed within %s: %d\n", config.Numerator, numeratorCount)
	fmt.Printf("  Total completed workflows started in last %s: %d\n", config.Denominator, denominatorCount)
	fmt.Printf("  SLO: %.2f%%\n", slo)
	fmt.Printf("  Query time: %s\n", time.Since(start))

	// Update Prometheus metrics
	SloGauge.Set(slo)
	SloQueryTime.Set(float64(time.Since(start).Milliseconds()))
	SuccessfulWorkflowsGauge.Set(float64(numeratorCount))
	TotalWorkflowsGauge.Set(float64(denominatorCount))

	return nil
}

// buildElasticsearchAggQuery creates the ES aggregation query to calculate SLO
func buildElasticsearchAggQuery() map[string]interface{} {
	// Calculate the time range: workflows that started in the last Y time
	startTimeThreshold := time.Now().Add(-1 * config.Denominator).Format(time.RFC3339)

	// X duration in milliseconds for script comparison
	xMilliseconds := config.Numerator.Milliseconds()

	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						// StartTime >= now - Y (e.g., last 28 days)
						"range": map[string]interface{}{
							"StartTime": map[string]interface{}{
								"gte": startTimeThreshold,
							},
						},
					},
					{
						// Only include workflows that have closed
						"exists": map[string]interface{}{
							"field": "CloseTime",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			// Total completed workflows in the time range (denominator)
			"total_completed": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"must": []map[string]interface{}{
							{
								"exists": map[string]interface{}{
									"field": "CloseTime",
								},
							},
						},
					},
				},
			},
			// Workflows completed within X time (numerator)
			"completed_within_slo": map[string]interface{}{
				"filter": map[string]interface{}{
					"bool": map[string]interface{}{
						"must": []map[string]interface{}{
							{
								// Must have CloseTime
								"exists": map[string]interface{}{
									"field": "CloseTime",
								},
							},
							{
								// Must be Completed or Terminated
								"terms": map[string]interface{}{
									"ExecutionStatus": []string{"Completed", "Terminated"},
								},
							},
							{
								// Use script to check if (CloseTime - StartTime) <= X
								"script": map[string]interface{}{
									"script": map[string]interface{}{
										"source": fmt.Sprintf(
											"doc['CloseTime'].value.toInstant().toEpochMilli() - doc['StartTime'].value.toInstant().toEpochMilli() <= %d",
											xMilliseconds,
										),
										"lang": "painless",
									},
								},
							},
						},
					},
				},
			},
		},
		"size": 0, // Don't return documents, only aggregations
	}
}

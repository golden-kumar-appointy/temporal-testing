package config

import "time"

const (
	// TemporalHost = "localhost:7233"
	TemporalHost = "127.0.0.1:6033"
	TaskQueue    = "my-task-queue"
	Namespace    = "default"

	// Elasticsearch configuration
	// ElasticsearchURL is the URL for Temporal's Elasticsearch visibility store
	// Default when using kubectl port-forward: http://localhost:9200
	ElasticsearchURL = "http://localhost:9200"

	// Temporal visibility index pattern in Elasticsearch
	// Temporal uses this index pattern for workflow visibility data
	TemporalVisibilityIndex = "temporal_visibility_v1_dev"
)

// SLO calculation configuration
const (
	X                    = 1 * time.Hour       // Workflows must complete within this duration
	Y                    = 28 * 24 * time.Hour // Look back period
	PrometheusScrapeTime = 3 * time.Second
)

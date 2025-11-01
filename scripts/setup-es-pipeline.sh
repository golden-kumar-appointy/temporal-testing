#!/bin/bash

# Setup Elasticsearch ingest pipeline for Temporal visibility index
# This script creates a pipeline that computes ExecutionDurationMs on document ingestion

ES_URL="${ELASTICSEARCH_URL:-http://localhost:9200}"
PIPELINE_NAME="temporal-duration-pipeline"

echo "Creating ingest pipeline: $PIPELINE_NAME"

curl -X PUT "$ES_URL/_ingest/pipeline/$PIPELINE_NAME" \
  -H 'Content-Type: application/json' \
  -d '{
  "description": "Calculates workflow execution duration in milliseconds",
  "processors": [
    {
      "script": {
        "description": "Calculate ExecutionDurationMs from StartTime and CloseTime",
        "lang": "painless",
        "source": "if (ctx.CloseTime != null && ctx.StartTime != null) { ZonedDateTime closeTime = ZonedDateTime.parse(ctx.CloseTime); ZonedDateTime startTime = ZonedDateTime.parse(ctx.StartTime); ctx.ExecutionDurationMs = ChronoUnit.MILLIS.between(startTime, closeTime); } else { ctx.ExecutionDurationMs = null; }"
      }
    }
  ]
}'

echo -e "\n\nPipeline created successfully!"
echo "Next step: Apply this pipeline to your Temporal visibility index"

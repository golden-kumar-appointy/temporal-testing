.PHONY: worker client

worker:
	go run cmd/worker/main.go

client:
	go run cmd/client/main.go

metrics:
	go run cmd/metrics/main.go


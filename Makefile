APP_NAME=ai-logging

.PHONY: fmt lint test run

fmt:
	go fmt ./...

lint:
	golangci-lint run ./...

test:
	go test ./...

run:
	go run ./cmd/web

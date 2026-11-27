.PHONY: run test build fmt vet cover

run:
	go run ./cmd/api

test:
	go test ./...

build:
	mkdir -p bin
	go build -o bin/subscription-service ./cmd/api

fmt:
	gofmt -w cmd internal migrations

vet:
	go vet ./...

cover:
	go test ./internal/service -coverprofile=coverage.out
	go tool cover -func=coverage.out

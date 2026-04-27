.PHONY: run build tidy fmt vet test

run:
	go run ./cmd/api

build:
	go build -o bin/server ./cmd/api

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

.PHONY: run build tidy fmt vet test

run:
	go run ./cmd

build:
	go build -o bin/server ./cmd

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

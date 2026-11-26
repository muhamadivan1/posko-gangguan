# Pintasan perintah. Di Windows tanpa make, salin perintah di bawah ke terminal.
.PHONY: jalan test cakupan build rapi

jalan:
	go run ./cmd/posko

test:
	go test -race ./...

cakupan:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

build:
	go build -o bin/posko ./cmd/posko

rapi:
	gofmt -w .
	go vet ./...

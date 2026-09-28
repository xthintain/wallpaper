.PHONY: test lint build run

test:
	go test ./...

lint:
	test -z "$$(gofmt -l .)"
	go vet ./...

build:
	mkdir -p bin
	go build -trimpath -o bin/wallpaperd ./cmd/wallpaperd

run:
	go run ./cmd/wallpaperd -config config.toml

.PHONY: build test lint clean run

build:
	go build -o evalkit ./cmd/evalkit

test:
	go test -race ./...

lint:
	golangci-lint run

clean:
	rm -f evalkit
	go clean

run:
	go run ./cmd/evalkit

validate:
	go run ./cmd/evalkit validate $(SUITE)

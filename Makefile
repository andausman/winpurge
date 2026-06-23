BIN := winpurge.exe

.PHONY: build test lint fmt check clean

build:
	go build -ldflags="-s -w" -o $(BIN) .

test:
	go test ./...

lint:
	go vet ./...

fmt:
	gofmt -l -w .

check: fmt lint test

clean:
	go clean
	rm -f $(BIN)

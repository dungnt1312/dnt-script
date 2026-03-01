.PHONY: build install clean test fmt lint

BINARY=vps
MAIN=cmd/vps/main.go

build:
	go build -o $(BINARY) $(MAIN)

install: build
	cp $(BINARY) /usr/local/bin/

clean:
	rm -f $(BINARY)

test:
	go test -v ./...

fmt:
	go fmt ./...

lint:
	golangci-lint run

deps:
	go mod tidy
	go mod download

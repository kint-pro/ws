VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o ws ./cmd/ws

test:
	go test ./...

install: build
	cp ws /usr/local/bin/ws

clean:
	rm -f ws

.PHONY: build test install clean

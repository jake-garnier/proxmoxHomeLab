.PHONY: build build-linux run test clean

BINARY_NAME = homelab-agent
VERSION = 0.2.0
LDFLAGS = -X main.version=$(VERSION)

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY_NAME) .

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS) -s -w" -o $(BINARY_NAME)-linux-amd64 .

run:
	go run .

test:
	go vet ./...
	go test -race ./...

clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME)-linux-amd64

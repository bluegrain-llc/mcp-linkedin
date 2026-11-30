.PHONY: build test check clean
build:
	CGO_ENABLED=0 go build -trimpath -o bin/mcp-linkedin ./cmd/mcp-linkedin
test:
	go test -race ./...
check:
	go vet ./...
	go test -race ./...
clean:
	rm -rf bin

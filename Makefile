.PHONY: run build test test-integration vet lint vuln fmt clean

BIN := devtote
export GOWORK := off

run:
	go run ./cmd/devtote

build:
	go build -trimpath -o $(BIN) ./cmd/devtote

test:
	go test -race ./...

test-integration:
	DEVTOTE_INTEGRATION=1 go test -v ./internal/core/diagram ./internal/tools/editor/jq ./internal/tools/editor/qr -run TestReal -count=1

vet:
	go vet ./...
	GOOS=linux go vet ./...
	GOOS=windows go vet ./...

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...

fmt:
	gofmt -s -w $$(find cmd internal -name '*.go' -type f -print)

clean:
	rm -f $(BIN)

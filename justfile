default:
    @just --list

# mautrix uses pure-Go Olm (goolm), so no libolm install is needed; sqlite still needs cgo
build:
    go build -o go-element ./cmd/go-element

test:
    go test -race ./...

lint:
    golangci-lint run -c .golangci.yml

tidy:
    go mod tidy

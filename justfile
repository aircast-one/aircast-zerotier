set shell := ["bash", "-eu", "-o", "pipefail", "-c"]

export GOWORK := "off"

test:
    go test -race ./...
    go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...

package:
    ./package.sh

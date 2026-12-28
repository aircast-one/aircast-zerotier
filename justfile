set shell := ["bash", "-eu", "-o", "pipefail", "-c"]

export GOWORK := "off"

test:
    go test -race ./...
    go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...

package:
    ./package.sh

publish: package
    go run github.com/aircast-one/aircast-cli/cmd/aircast-cli@v0.1.0 publish dist/zerotier.zip

# Building

## Prerequisites

- **Go**, at least the version in [go.mod](../../go.mod)
- **[golangci-lint](https://golangci-lint.run/)**, version 2

## Getting started

```sh
git clone https://github.com/ifeanyiecheruo/pathx
cd pathx
go build ./...
go test ./...
```

Before pushing, format the code and make sure all of these pass:

```sh
go mod tidy
go fmt ./...
go vet ./...
golangci-lint run
go test ./...
```

[CI](../../.github/workflows/ci.yml) runs these on Windows, Linux and macOS, and looks for known vulnerabilities. If it finds one in Go itself, raise the version in `go.mod`.

The examples have [their own instructions](../../examples/README.md#building).

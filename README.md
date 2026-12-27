# pathx

[![CI](https://github.com/ifeanyiecheruo/pathx/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ifeanyiecheruo/pathx/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ifeanyiecheruo/pathx.svg)](https://pkg.go.dev/github.com/ifeanyiecheruo/pathx)

A golang path handling library to prevent [path traversal attacks](docs/design.md#the-path-traversal-attack).

A program that builds file paths can be tricked into reading or writing files it never meant to touch.
With pathx you choose a safe root directory once, and pathx operations cannot escape it silently.

New to pathx or to path traversal? Start with [how pathx prevents path traversal](docs/design.md), or see it at work in the [examples](examples/README.md).

## Example

```go
uploads, err := pathx.ConvertToOSPath("/srv/uploads") // the folder to stay in
if err != nil {
    return err
}
image, err := uploads.ConvertAndJoin(name) // fails for "../../etc/passwd"
if err != nil {
    return err
}
data, err := image.ReadFile() // fails for a symlink that leads out of the folder
```

## Install

```sh
go get github.com/ifeanyiecheruo/pathx
```

pathx needs Go 1.26.12 or later, because older versions have known vulnerabilities, some of them in the [`os.Root`](https://pkg.go.dev/os#Root) that pathx relies on. It has no other dependencies.

## Stability

pathx is at version 0: it is tested on Windows, Linux and macOS, but its API may still change between minor versions, such as from v0.1 to v0.2. From v1.0.0 on, it will only change in compatible ways.

## Security

Please report vulnerabilities [privately](SECURITY.md).

## License

[MIT](LICENSE)

# Examples

Small programs that show how pathx is meant to be used in a real situation, next to the code that is usually written there and the bug it leads to.

Each example:

- is a complete program that you can run, with its own README
- marks where a classic bug would be introduced (`CLASSIC BUG`) and what prevents it (`WITH PATHX`), in comments beside the code
- has tests that carry out the attacks it describes
- is linted with rules that refuse the functions pathx replaces, which you can copy into your own project

They are written to be read, not to be deployed or imported.

| Example | Shows |
|---|---|
| [image-server](image-server/) | An HTTP server that stores uploads under names its clients choose, protected against path traversal and symlinks |

## Building

You need the same tools as for [the library](../docs/contributing/building.md#prerequisites).

Each example's README says how to run it. Before pushing a change to one, format the code and make sure all of these pass:

```sh
cd examples/image-server
go fmt
go vet
golangci-lint run
go test
```

Run them in the directory of the example, since golangci-lint only finds its own, stricter rules there.

The examples are part of the library's module, so they always build against the pathx beside them, and the library's own checks (`./...`) show when a change to pathx breaks one.

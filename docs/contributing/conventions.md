# Code conventions

## Naming

No single-letter variable names. Use descriptive short names: `plat` over `p`, `rec` over `w`, `req`/`resp` over `r`/`w`.

## Comments

Comments explain *why*, and possibly how at a high level, not *what*.
Don't restate what well-named identifiers already imply.
Don't place implementation details that can easily change in comments.
A comment is warranted when the code encodes a hidden constraint, a non-obvious invariant, or a workaround for a specific external behaviour.

Exported identifiers are the exception: each gets a doc comment describing its contract, because that is the library's documentation.

## Layout

Order code as follows:

1. Public constants
2. Private constants
3. Public functions
4. Public structs, each followed by its methods
5. Private structs, each followed by its methods
6. Private functions

Where possible, referenced constants, structs, and functions come after the code that refers to them.

## Initialization

Never use `init()`. It runs invisibly, cannot return errors, cannot be tested in isolation, and makes startup order implicit. Use an explicit constructor function that the caller invokes and that returns an error on failure.

## Context

Only use `context.Background()` in tests. Library code that needs a context accepts one from its caller.

## Error handling and logging

No error may be silently discarded. Handle it inline or return it to the caller.

Do not print, and do not log with the default logger or a privately created one. What gets logged, and where, is the calling application's decision.

**Deferred cleanup**: when a deferred `Close` or `Flush` can fail, join its error into the returned one:

```go
func readConfig(name string) (data []byte, err error) {
    file, err := os.Open(name)
    if err != nil {
        return nil, err
    }
    defer func() {
        err = errors.Join(err, file.Close())
    }()

    return io.ReadAll(file)
}
```

**Goroutine errors**: pass them back to the caller, never drop them inside the goroutine.

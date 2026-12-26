# image-server

An HTTP server that stores the images clients upload, under names the clients choose, and serves them back.

A name from a client becomes a path on the server's disk, which is where path traversal bugs come from. This example shows where they get in, and how pathx keeps them out.

**It is an example of handling paths, not a server to put on the internet.** In case someone does, every request needs a [username and password](#credentials).

## Run it

From the root of the repository:

```sh
go run ./examples/image-server -username USERNAME -password PASSWORD -directory uploads
```

| Flag | Default | |
|---|---|---|
| `-username` | None: required | The username clients must give |
| `-password` | None: required | The password clients must give |
| `-address` | `localhost:8080` | Where to listen |
| `-directory` | `image-server` in the temporary directory | Where to store images |

Then upload an image, and download it again:

```sh
curl -u USERNAME:PASSWORD -T cat.png http://localhost:8080/images/pets/cat.png
curl -u USERNAME:PASSWORD -o copy.png http://localhost:8080/images/pets/cat.png
```

It takes GIF, JPEG and PNG images of up to 10 MiB.

## Credentials

The server does not start without a username and password, and has no default ones. Requests that do not carry them are answered with `401 Unauthorized`.

Choose a password that you use nowhere else:

- As an argument, it can be seen in your shell's history, and by others on the same computer in the list of running programs.
- HTTP basic authentication does not encrypt it, nor does this server. Beyond your own computer, put the server behind something that adds HTTPS.

## Attack it

`%2F` is an encoded `/`. The router decodes it only after it has chosen a route, so it does not clean the `..` away, and the server gets the name `../secret.png`:

```sh
curl -u USERNAME:PASSWORD http://localhost:8080/images/..%2Fsecret.png
```

The answer is `400 Bad Request`, whether or not there is such a file.

## The classic bugs

Look for `CLASSIC BUG` and `WITH PATHX` in the code.

| Bug | Attack | Where |
|---|---|---|
| Joining the name onto the directory | `../secret.png` leaves the uploads | `imageAt` in [server.go](server.go) |
| Checking the result with `strings.HasPrefix` | `../uploads-private/x.png` starts with the same text | `imageAt` in [server.go](server.go) |
| Opening a checked path as text | A symlink in the uploads leads out of them | `download` in [server.go](server.go) |
| Writing to a checked path as text | The same, but the attacker's data is written there | `store` in [server.go](server.go) |
| Keeping a relative directory | It means another place once the current directory changes | `uploadsDirectory` in [main.go](main.go) |

The tests carry out these attacks on names and symlinks. They also check that joining, the prefix check and reading through a symlink really are open to them, so that the comments stay true.

## The linter rules

[.golangci.yml](.golangci.yml) has [golangci-lint](https://golangci-lint.run/) 2.x refuse the functions of `os`, `path/filepath` and `net/http` that take or give a path as text, and say what to use instead:

```text
use of `filepath.Join` forbidden because "it lets \"..\" climb out of the
directory; make a pathx.OSSubPath of the name and use pathx.OSPath.Join"
```

See [Building](../README.md#building) for how to run it.

To use the rules in your own project, copy the file. They have limits:

- They cannot see a path built by hand (`directory + "/" + name`), nor one given as text to another library.
- `OSPath.String` is allowed, because it is the explicit way to leave pathx.
- Tests are exempt, so that they can check pathx from the outside.

An exception needs a reason: `//nolint:forbidigo // why`.

# Security policy

## Reporting a vulnerability

Please report it privately, not in a public issue: [open a private report](https://github.com/ifeanyiecheruo/pathx/security/advisories/new) on GitHub. Only the maintainers can see it.

Say which version of pathx and Go you use, on which system, and how to reproduce the problem. A short program or test is ideal.

## What counts

Any way for a path to leave its root that the code did not ask for: through the text of a name, a symlink, or a race between a check and its use.

These are known and documented, so they are no vulnerabilities in themselves:

- [leaving a root on purpose](docs/design.md#leaving-on-purpose), such as with `String` or `EvalSymlinks`
- [what pathx does not do](docs/design.md#what-it-does-not-do), such as noticing hard links

A vulnerability in Go itself, such as in `os.Root`, goes to [the Go project](https://go.dev/doc/security/policy). Tell us too if it affects pathx, so that we can require the fixed version.

## Supported versions

Fixes go into the newest release.

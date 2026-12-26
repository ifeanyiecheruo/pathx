# Testing

Every contract gets a test. If you add a function or change observable behaviour, add or update a test that would fail if the contract were broken.

## Package placement

Public interfaces get black-box tests in `package pathx_test`. Internal helpers that need access to unexported identifiers get white-box tests in `package pathx`.

## What to test

Test the contract, not the implementation. Avoid testing exact error messages that aren't part of a public contract, or internal state that isn't observable through the public interface.

## External dependencies

The test suite has no external dependencies: no network and no database. Tests that need the filesystem use only `t.TempDir()`.

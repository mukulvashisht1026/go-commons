# go-commons

The original repository contained only its GPL license. This is now a small Go **library scaffold**, with one implemented helper and a runnable local example. It does not implement business services, storage, or network APIs. The existing `LICENSE` is retained.

`commons.UniqueStrings` removes duplicate strings while preserving their first-seen order and leaving its input unchanged. Empty strings are valid; empty input produces an empty slice.

Requires Go 1.20+; no third-party modules are required.

```sh
make run       # prints [alpha beta]
make check
make build     # produces bin/example
make docker-build
make docker-run
```

The Docker image executes the example and exits. It is not a server and exposes no ports.

## TODO

- Define the scope of shared helpers and supported Go versions before expanding the API.
- Add examples and boundary tests for each new helper; avoid a catch-all service package.
- Set a release/version policy and run supported Go versions in CI.
- Confirm module ownership and licensing expectations before publishing a release.

# free-spice

An independent circuit simulator written in Go, targeting unencrypted PSpice-compatible netlists and manufacturer behavioral models.

**Status:** initial netlist frontend, source dependency discovery and external model registration implemented. Circuit elaboration and numerical simulation are not implemented yet.

## Build and test

Requires Go 1.24 or newer.

```sh
go test ./...
go vet ./...
go build ./cmd/...
go run ./cmd/free-spice --version
go run ./cmd/free-spice --help
go run ./cmd/free-spice parse --require-end examples/rc/charging.cir
```

See [Netlist frontend](docs/netlist.md), [Architecture](docs/architecture.md), [Roadmap](docs/roadmap.md), and [Compatibility](docs/compatibility.md).

The module path is provisionally `free-spice` until a canonical remote repository is selected. No external dependencies or license have been selected yet.

See [Compilation environment](docs/compiler-environment.md) and [Compilation pipeline](docs/compilation.md) for the multi-source preparation API.

See [Revised compiler architecture](docs/compiler-architecture.md).

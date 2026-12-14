# floatilla-core

The core of floatilla v2: an event-driven harness that runs coding agents
around the clock. This repo holds the protobuf contract, the sources
(`source-github`, `source-plane`, `source-schedule`), the rules daemon, the
launcher, the ledger, the gateway and the local compose stack.

The v1 proof of concept is preserved under the `poc-final` tag.

- Plan and milestones: `docs/specs/`, starting with `00-overview.md`
- Architecture: `docs/architecture-v2.md`
- Decisions: `docs/adr/`
- Terms: `GLOSSARY.md`
- Work is tracked in Plane as `FLOAT-*` tickets.

## Develop

Requires Go (version in `go.mod`). buf and the protoc plugins run through
`go tool` (pinned in `tools/`), so nothing else needs installing.

```sh
make help       # list the targets
make generate   # regenerate gen/go from proto/
make check      # gofmt, generated code, buf lint/breaking, vet, build, test: the same as CI
```

The contract and how to change it: `docs/contract.md`.

## License

See `LICENSE`.

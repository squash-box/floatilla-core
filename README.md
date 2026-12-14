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

Requires Go (version in `go.mod`).

```sh
make check   # gofmt, vet, build and test: the same as CI
```

## License

See `LICENSE`.

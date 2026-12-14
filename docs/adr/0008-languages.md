# Go for services and CLI, TypeScript for the runner, protobuf for the contract

- **Go:** every core service, the sidecar and the CLI/TUI (Bubble Tea), for its first-class NATS, CEL, Docker and OpenTelemetry libraries and static binaries.
- **TypeScript:** the in-sandbox runner, because both agent SDKs (Claude Agent SDK now, Codex SDK later) are TypeScript.
- **protobuf + buf + Connect:** the contract, with `buf breaking` across the three repos.

The runner drives harnesses through an adapter interface. v1 ships only Claude; OpenAI/Codex is a later revision.

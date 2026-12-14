# Provisioning is the security boundary: a sidecar outside the sandbox

Agents run in bypass-permissions mode, so there are no tool-level prompts. They are safe because they can only reach what we provision. A Go sidecar outside the sandbox:
- bridges the bus with run-scoped credentials;
- enforces an egress allow-list;
- injects every credential into outbound requests (model API or subscription token, git push, actions);
- sends heartbeats;
- uploads transcripts.

The sandbox holds no secrets, so neither a prompt injection nor a leaked transcript can exfiltrate any.

## Considered Options

- A single in-sandbox runner with scoped tokens: simpler, but secrets would live in the sandbox.

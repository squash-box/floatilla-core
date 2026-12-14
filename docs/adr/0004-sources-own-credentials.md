# Source containers own the external credentials and all write-back

Each external system (GitHub, Plane) has one source container. It ingests changes (polling or webhooks) and is the only component that holds that system's long-lived credentials. Daemons and agents request writes (comment, transition, merge) as actions on the bus. The source enforces an allow-list per agent kind, deployment ownership, `env` and the kill switches before acting.

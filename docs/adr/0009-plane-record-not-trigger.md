# Plane is the record of work and conversation, not the trigger

Flows start with an explicit dispatch from the TUI/CLI (later, from an automatic dispatcher that emits the same event), never from a Plane state change. Plane holds the work items, the spec and ticket hierarchy, checkpoints and the human↔agent conversation. Floatilla writes state transitions back to it. Plane comments are consumed as events, so a reply resumes a waiting refiner. The legacy "Ready for agent" and "Agent working" states have been removed.

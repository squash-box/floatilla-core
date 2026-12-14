# Event-driven core with rule daemons, not a workflow engine

Sources publish typed events to a bus. Daemons apply versioned YAML/CEL rules, and either dispatch runs or request actions. Agents publish typed results, which trigger the next rule. Multi-step flows emerge from rules chaining through events, so there is no central workflow engine and no parked tasks. We chose this so that every step is an event that can be replayed, scored and backtested, including changes to the workflow itself (rules replay).

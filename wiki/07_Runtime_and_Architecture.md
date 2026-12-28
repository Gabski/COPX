# ⚙️ Runtime & Architecture

- `cmd/copx`: the command line
- `internal/lang`: lexer, parser and condition evaluation
- `internal/engine`: project loading, sources, actions, memory and the one-second loop
- `internal/ui`: the live view (`copx run -ui`), bound to 127.0.0.1

Manifest:
```toml
[project]
name = "system_monitor"
version = "0.1.0"

[rules]
paths = ["rules/*.copx"]

[contexts]
paths = ["contexts/*.copx"]

[tests]
paths = ["tests/*.copx"]

[policies]
refresh_interval.system = "2s"
```

Unknown settings, context values and actions are load errors.

**Planned:** temporal windows (`WITHIN`, `DURING`), SLO and budget enforcement, audit trail.

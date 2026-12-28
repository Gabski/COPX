# ⚔️ Conflict Resolution & Agents

## Conflicts
Two rules conflict when their actions change the same resource. Of the rules that are active at the same time, only the one with the higher `PRIORITY` runs; with equal priority, the earlier one (by file path, then position). When it stops being active, the other one runs again.

| Resource | Actions |
|---|---|
| theme | `ui.set_theme` |
| display | `ui.dim_display`, `ui.restore_display` |
| mode | `ops.set_mode`, `ops.restore_mode` |
| yours | actions in `copx.toml` with the same `resource` |

Alerts and log messages never conflict.

## Agents (planned)
The interpreter does not run this yet.

```copx
AGENTS { ui_agent, perf_agent, privacy_agent }
PROPOSE ui_agent: ui.enable_video()
DECIDE USING weighted_consensus(weights={ui:0.3, perf:0.5, privacy:0.2})
```

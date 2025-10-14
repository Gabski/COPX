# ⚔️ Conflict Resolution & Agents

## Strategy
```copx
RESOLVE conflicts USING {
  strategy: highest_priority_wins,
  tiebreaker: specificity,
  compose: commutative_safe_only
}
```

## Agents
```copx
AGENTS { ui_agent, perf_agent, privacy_agent }

PROPOSE ui_agent: ui.enable_video()
PROPOSE perf_agent: ui.disable_video() WHEN ctx.device.bandwidth<2
PROPOSE privacy_agent: ui.blur_faces() WHEN consent==false

DECIDE USING weighted_consensus(weights={ui:0.3, perf:0.5, privacy:0.2})
```
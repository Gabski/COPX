# 🧪 Testing & Simulation

```copx
TEST "night_mode":
  GIVEN time="2025-10-14T02:30:00+02:00", system.network=online
  EXPECT ui.set_theme("dark") == fired
  EXPECT ui.restore_display() == not_fired
```

```bash
copx test .
```

`EXPECT` also takes a condition, checked after the rules ran: `EXPECT memory.mood == stressed`.

A test reads no source and runs no action: rules see only the `GIVEN` values, assumed to have held long enough for every `FOR`. Policies and conflict resolution apply.

**Planned:** `SIMULATE` with traces.

# 🧪 Testing & Simulation

```copx
TEST "night_offline":
  GIVEN time="2025-10-14T02:30:00+02:00", ctx.system.network=offline
  EXPECT ui.set_theme("dark") == fired
  EXPECT ui.enable_cache() == fired

SIMULATE day:"Monday", weather:"rain", mood_seq:["ok","tired"]
  TRACE rules_fired SAVE "trace.json"
```
# 🧠 Language

## Building blocks
- **Context** • **Sources** • **Rules** • **Actions** • **Transactions** • **Policies** • **SLO/BUDGET** • **Macros/LET** • **Agents** • **Tests/Simulate**

## Types
```copx
type Battery = Int in [0..100]
enum Net { offline, unstable, online }
record User { id:String, mood:Enum("happy","tired","neutral")? }
```

## Expressions & Temporal
- `AND`, `OR`, `NOT`, comparisons, sets, ranges
- `FOR 30s`, `WITHIN 5m`, `UNTIL expr`
- Aggregations: `agg.rate`, `agg.avg`, windows

## Rules
```copx
RULE OfflineCache:
  WHEN ctx.system.network == offline FOR 30s
  DO ui.enable_cache() WITH retry {attempts:3, backoff:"exp", base:1s}
```
# 🔄 Transactions & SLOs

## Transactions (Sagas)
```copx
TRANSACTION EnergySaver:
  TRY:
    ops.set_mode("low_power")
    ui.dim_display(0.3)
  COMPENSATE:
    ops.restore_mode()
    ui.restore_display()

RULE LowBattery:
  WHEN system.battery < 10
  DO EnergySaver
```

`COMPENSATE` step *n* undoes `TRY` step *n*, so both lists have the same length. When a `TRY` step fails, the steps done before it are undone, newest first. Compensation runs only on failure, not when the condition stops being true.

## SLOs & Budgets (planned)
The interpreter does not run this yet.

```copx
SLO api_latency_p95 < 250ms
BUDGET openai_daily <= 20 EUR

RULE ProtectSLO:
  WHEN violates(SLO:api_latency_p95) FOR 3m
  DO ops.switch_read_replica()
```

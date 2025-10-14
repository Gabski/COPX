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
  WHEN ctx.system.battery < 10
  DO EnergySaver
```

## SLOs & Budgets
```copx
SLO api_latency_p95 < 250ms
BUDGET openai_daily <= 20 EUR

RULE ProtectSLO:
  WHEN violates(SLO:api_latency_p95) FOR 3m
  DO ops.switch_read_replica()

RULE StayInBudget:
  WHEN predict(cost_end_of_day, vendor:"openai") > budget("openai_daily")
  DO ai.downshift_model(to:"small")
```
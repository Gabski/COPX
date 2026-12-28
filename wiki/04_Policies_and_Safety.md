# 🛡️ Policies & Safety

A policy forbids actions while a condition holds. It applies to the rules that name it with `ENFORCING`.

```copx
POLICY Quiet {
  FORBID ui.show_alert IF time.local.hour in [22..6]
}

RULE HighCPU:
  WHEN system.cpu_percent > 80
  DO ui.show_alert("High CPU usage") ENFORCING Quiet
```

If the policy condition cannot be evaluated, for example because a value is missing, the action is forbidden. For a transaction, a forbidden `TRY` step blocks the whole transaction.

**Planned:** effect annotations (`idempotent`, `transactional`, `external_side_effect`) and masking in source transforms.

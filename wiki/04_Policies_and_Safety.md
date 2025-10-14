# 🛡️ Policies & Safety

Policies embed compliance and safety into execution.

```copx
POLICY PRIVACY {
  FORBID send_personal_data IF ctx.user.id == ""
  FORBID send_image IF ctx.system.network == offline
}

RULE UploadScreen:
  WHEN ctx.system.network == online
  DO ai.upload_image("screen.png") ENFORCING PRIVACY
```

- Effect annotations: `idempotent`, `transactional`, `external_side_effect`
- Masking in `map` transforms: `hash(...)`, `redact(...)`
# 🌍 Overview

COPX unifies **context awareness**, **declarative adaptation**, and **operational safety**.

### Why
- Context changes constantly (users, devices, networks, costs, regulations).
- Scattered `if/else` and feature flags do not scale.
- Adaptive systems need **guardrails** (privacy, budgets, SLOs, reversibility).

### Core principles
- **Context-first**: typed schemas and live sources.
- **Rules & layers**: `WHEN ... DO ...` with priorities and temporal scopes.
- **Temporal logic**: `FOR`, `DURING`, `WITHIN`, `UNTIL`.
- **Governance**: `POLICY`, `SLO`, `BUDGET` enforced at decision time.
- **Transactions**: `TRY/COMPENSATE` sagas for safe workflows.
- **Uncertainty**: `confidence` and `fuzzy(...)` for probabilistic inputs.
- **Agents & consensus**: collaborative decisions.
- **Interop**: actions implemented in your stack (C++/Python/JS/Rust).

### Quick tour
```copx
context App {
  user:{ id:String, plan:Enum("free","pro")? }
  system:{ network:Enum("offline","unstable","online"), battery:Int in [0..100] }
}

RULE EnablePro PRIORITY 60:
  WHEN ctx.user.plan=="pro" AND ctx.system.network==online
  DO ui.enable_pro_features()

TRANSACTION EnergySaver:
  TRY:        ops.set_mode("low_power"); ui.dim_display(0.3)
  COMPENSATE: ops.restore_mode();        ui.restore_display()
```
# 🧭 COPX — Context-Oriented Programming eXtended

**COPX** is a paradigm and DSL for **context-adaptive software**. It treats context (user, system, environment, costs, policies) as a first-class citizen and lets you declare *what should happen under which conditions*, with temporal logic, conflict resolution, policies, transactions, SLOs and budgets.

> From static code to **living systems**.

## Quick example
```copx
context App {
  user: { id:String, plan:Enum("free","pro")? }
  system: { network:Enum("offline","unstable","online"), battery:Int in [0..100] }
}

RULE AutoDark PRIORITY 50:
  WHEN time.local.hour in [21..6] AND ctx.system.network != offline
  DO ui.set_theme("dark")
```

## Repository structure
```
copx.toml           # project manifest
contexts/           # typed context schemas
rules/              # adaptive rules & transactions
actions/            # host-implemented FFI actions
tests/              # test & simulation scenarios
wiki/               # full documentation
```

## Docs
- Start with **[Home](wiki/Home.md)** or jump to:
  - [Overview](wiki/01_Overview.md) • [Language](wiki/02_Language.md) • [Context Sources](wiki/03_Context_Sources.md)
  - [Policies & Safety](wiki/04_Policies_and_Safety.md) • [Transactions & SLOs](wiki/05_Transactions_and_SLOs.md)
  - [Conflict Resolution & Agents](wiki/06_Conflict_and_Agents.md) • [Runtime](wiki/07_Runtime_and_Architecture.md)
  - [Testing & Simulation](wiki/08_Testing_and_Simulation.md) • [Examples](wiki/09_Examples.md) • [Philosophy](wiki/10_Philosophy.md)

## Usage (conceptual)
1. Define contexts in `contexts/` and bind **sources** (URL/XML/JSON/DB/FS/Stream/gRPC/Webhook).
2. Describe adaptive behavior in `rules/` using `RULE ... WHEN ... DO ...` and temporal logic.
3. Implement **actions** in your host language under `actions/` (FFI).
4. Validate with `tests/` via simulation/time-travel (CLI TBD).

## License
MIT License

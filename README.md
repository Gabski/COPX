# 🧭 COPX — Context-Oriented Programming eXtended

**COPX** is an emerging paradigm and DSL for **context-adaptive software**, currently in its foundational concept phase. This project aims to revolutionize how we think about programming by introducing a new way of building adaptive systems. It treats context (user, system, environment, costs, policies) as a first-class citizen and lets you declare *what should happen under which conditions*, with temporal logic, conflict resolution, policies, transactions, SLOs and budgets.

> From static code to **living systems**.

## Vision

COPX is being developed as a foundational concept that aspires to popularize a new approach to programming. The goal is to establish a programming paradigm that better reflects the dynamic, context-rich nature of modern software systems. While currently in its early stages, COPX aims to grow into a community-driven standard for building adaptive, context-aware applications.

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

## Applications & Use Cases

COPX is particularly well-suited for:

### Multi-Server & Distributed Systems
- Managing multiple MCP (Master Control Program) servers with dynamic load balancing
- Coordinating distributed systems with context-aware decision making
- Handling failover and recovery scenarios across server clusters
- Adaptive resource allocation based on server health and load

### Smart Home & IoT
- Intelligent home automation with multi-device coordination
- Context-aware environmental controls (lighting, HVAC, security)
- Device state management and power optimization
- Adaptive scheduling based on user presence and preferences

### Data Integration & Processing
- Real-time data stream processing with context-based routing
- Multi-source data aggregation with adaptive filtering
- Intelligent data transformation based on source characteristics
- Dynamic data quality and validation rules

### Advanced Applications
- Edge computing with context-based workload distribution
- AI/ML model deployment with context-aware serving
- Regulatory compliance with dynamic policy enforcement
- Mission-critical systems with SLO guarantees
- Autonomous systems with multi-agent coordination
- Energy management systems with adaptive optimization

## License
MIT License

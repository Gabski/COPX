# 🧭 COPX — Context-Oriented Programming eXtended

**COPX** is an emerging paradigm and DSL for **context-adaptive software**, currently in its foundational concept phase. This project aims to revolutionize how we think about programming by introducing a new way of building adaptive systems. It treats context (user, system, environment, costs, policies) as a first-class citizen and lets you declare *what should happen under which conditions*, with temporal logic, conflict resolution, policies, transactions, SLOs and budgets.

> From static code to **living systems**.

## Vision

COPX is being developed as a foundational concept that aspires to popularize a new approach to programming. The goal is to establish a programming paradigm that better reflects the dynamic, context-rich nature of modern software systems. While currently in its early stages, COPX aims to grow into a community-driven standard for building adaptive, context-aware applications.

## Quick example
```copx
RULE AutoDark PRIORITY 50:
  WHEN time.local.hour in [21..6] AND system.network != offline
  DO ui.set_theme("dark")
```

## Status
The interpreter is written in Go. It runs rules with `FOR`, memory (`REMEMBER`, `FORGET`, `CHANGES`), transactions, policies, typed contexts, priority-based conflict resolution and `TEST` blocks. SLOs, budgets, agents and simulation are **planned**; see [Language](wiki/02_Language.md) for the exact syntax that works.

## Example: laptop guard
[`examples/laptop-guard`](examples/laptop-guard) is a working COPX program that sends desktop notifications about the battery, disk, memory and network of your machine.

To see the language react within seconds, run the [smart home demo](examples/smart-home) on simulated sensors, or the [AI agent demo](examples/ai-agent), where rules manage an agent's context, model and tools. The [conversation demo](examples/conversation) models the context of a mind that follows a chat.

## Live view
`copx run <project> -ui` serves a page on this computer that shows what happened, the state of every rule, the memory and the context. Try it with `go run ./cmd/copx run examples/conversation -ui`.

## Repository structure
```
copx.toml           # project manifest
rules/              # adaptive rules and transactions
contexts/           # typed context schemas
tests/              # test scenarios
examples/           # working programs
cmd/, internal/     # the interpreter
wiki/               # documentation
```

## Docs
- Start with **[Home](wiki/Home.md)** or jump to:
  - [Overview](wiki/01_Overview.md) • [Language](wiki/02_Language.md) • [Policies & Safety](wiki/04_Policies_and_Safety.md) • [Transactions & SLOs](wiki/05_Transactions_and_SLOs.md)
  - [Conflict Resolution & Agents](wiki/06_Conflict_and_Agents.md) • [Runtime](wiki/07_Runtime_and_Architecture.md) • [Testing & Simulation](wiki/08_Testing_and_Simulation.md) • [Philosophy](wiki/10_Philosophy.md)
  - Planned features: [Context Sources](wiki/03_Context_Sources.md) • [Examples](wiki/09_Examples.md)

## Installation

Needs Go 1.24 or newer. From the repository root:

```bash
go install ./cmd/copx
```

## Usage

```bash
copx validate .     # check rules and configuration
copx test .         # run the TEST blocks
copx run .          # run until Ctrl+C
copx run . -v -t 30 # verbose, stop after 30 seconds
copx run . -ui      # live view at http://127.0.0.1:7777
copx status .
copx stop .
```

`copx.toml` lists the rule, context and test files and how often sources are read. Your own sources and actions are programs in any language; see [Language](wiki/02_Language.md#your-own-sources-and-actions).

## Development

```bash
go test ./...
```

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

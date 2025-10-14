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

## Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/copx.git
cd copx

# Create and activate virtual environment (optional but recommended)
python -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate

# Install the package in development mode
pip install -e .
```

## COPX Program Structure

A COPX program consists of:

1. `copx.toml` - Program configuration:
   ```toml
   [project]
   name = "my_program"
   version = "0.1.0"

   [engine]
   resolve = "highest_priority_wins"
   compose = "commutative_safe_only"

   [contexts]
   paths = ["contexts/*.copx"]

   [rules]
   paths = ["rules/*.copx"]

   [actions]
   python = ["actions/*.py"]
   ```

2. `contexts/*.copx` - Context definitions:
   ```copx
   context App {
     system: {
       memory_percent: Float in [0..100],
       cpu_percent: Float in [0..100]
     }
   }
   ```

3. `rules/*.copx` - Adaptive rules:
   ```copx
   RULE HighMemoryAlert PRIORITY 80:
     WHEN ctx.system.memory_percent > 80
     DO ui.show_alert("High memory usage!")
   ```

4. `actions/*.py` - Action implementations:
   ```python
   def show_alert(message: str):
       print(f"[ALERT] {message}")
   ```

## Usage

### Basic Commands
```bash
# Run a COPX program
copx run .

# Run with verbose logging
copx run . -v

# Check program status
copx status .

# Stop running program
copx stop .

# Validate program structure
copx validate .
```

### Development Workflow
1. Create a new directory for your COPX program
2. Copy the example `copx.toml` and customize it
3. Create your contexts in `contexts/*.copx`
4. Define your rules in `rules/*.copx`
5. Implement actions in `actions/*.py`
6. Run `copx validate .` to check your program
7. Run `copx run .` to start your program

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

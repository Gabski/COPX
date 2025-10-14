# ⚙️ Runtime & Architecture

1. Parser & Type Checker → typed AST
2. Planner → evaluate predicates & temporal windows
3. Resolver → priorities, specificity, policies, SLO/BUDGET, agents
4. Executor → actions with idempotency, retry/backoff, deadlines, transactions
5. Trace Engine → full audit trail

Manifest:
```toml
[project]
name = "copx"
version = "0.1.0"

[ffi.python]
actions = ["actions/ui.py"]

[engine]
resolve = "highest_priority_wins"
compose = "commutative_safe_only"
```
# 🧠 Language

This page describes what the interpreter runs. Anything else is a load error.

## Rules
```copx
RULE Name PRIORITY 80:          # PRIORITY is optional, default 0
  WHEN system.memory_percent > 75 AND NOT system.network == offline FOR 30s
  DO ui.show_alert("Memory: ${system.memory_percent}%")
```

`FOR 30s` (optional) makes the rule wait until the whole condition has been true that long.

`DO` takes actions and memory writes separated by `;`, or the name of a [transaction](05_Transactions_and_SLOs.md). `ENFORCING Name` after it applies a [policy](04_Policies_and_Safety.md).

A file may hold any number of rules. Comments start with `#` or `//`.

## Conditions
- `==`, `!=`, `<`, `<=`, `>`, `>=`; text supports only `==` and `!=`
- `message contains "exam"`: the text includes the other one, ignoring case
- `x in [a..b]`, inclusive; if `a > b` the range wraps, so `[21..6]` is night
- `AND`, `OR`, `NOT`, parentheses; `NOT` binds tightest, then `AND`
- Values: numbers, `"text"`, `true`, `false`, bare enum words such as `offline`
- `ctx.system.network` and `system.network` are the same value
- A missing value makes a comparison *unknown*; `NOT` of unknown is still unknown, and only a true condition fires

## Memory
```copx
RULE Note:
  WHEN talk.message contains "exam" AND NOT KNOWN memory.note
  DO REMEMBER note = talk.message; REMEMBER in_mind = true FORGET AFTER 10s
```
- `REMEMBER name = value` stores a number, text, `true`/`false` or a copy of a context value; read it as `memory.name`
- `FORGET AFTER 10s` drops it once no rule has written it for that long
- `FORGET name` drops it at once
- `KNOWN path` is true when a value exists, `NOT KNOWN path` when it does not
- `CHANGES path` is true at the moment a value appears or becomes different

Writes take effect after all rules were checked, so the order of rules does not matter. Two rules writing the same name conflict, and the higher priority wins. Memory is lost when the program stops.

## When an action runs
A rule runs its action when the condition becomes true. While it stays true, the action runs again only when its arguments change. A failed action is not retried until then. Rules are checked every second, higher priority first; conflicting rules are [resolved by priority](06_Conflict_and_Agents.md).

## Built-in context
| Value | Source |
|---|---|
| `time.local.hour` | clock |
| `system.cpu_percent`, `system.memory_percent`, `system.memory_used`, `system.memory_total` | this machine |
| `system.network` (`online`, `offline`) | TCP connection to 8.8.8.8 |
| `system.battery` (percent) | Linux only; missing elsewhere |
| `gold.price`, `gold.timestamp`, `gold.last_update` | NBP API |
| `random.value` (1–100), `random.range` | random generator |

A source runs only when a rule reads from it.

## Built-in actions
`ui.set_theme(text)`, `ui.show_alert(text)`, `ui.log_info(text)`, `ui.dim_display(number)`, `ui.restore_display()`, `ops.set_mode(text)`, `ops.restore_mode()`

They print to the terminal; they do not change the real display or power mode.

## Your own sources and actions
Any program in any language, declared in `copx.toml`. It runs in the project directory with a 10 s timeout.

```toml
[sources.weather]
command = ["python3", "weather.py"]   # prints one JSON object
interval = "30s"

[actions."home.light"]
command = ["./light.sh"]              # the rule arguments are appended
resource = "light"                    # optional, see conflict resolution
```

Rules then read `weather.temperature` and call `home.light("kitchen")`.

## Types
```copx
context App {
  weather: { temperature: Float in [-50..60], sky: Enum("clear","cloudy"), station: String?, rain: Bool }
}
```
Built-in values are already typed. A `context` block types the values of your own sources: a rule that compares a wrong type, an unknown enum value or an undeclared field fails at load, and a source value that does not fit is ignored. A source without a block may return anything.

## Planned
SLOs and budgets, `WITHIN` / `DURING` / `UNTIL`, `retry`, agents, simulation, `source` declarations, `type` / `enum` / `record`.

# Laptop guard

A desktop watchdog written in COPX: it warns about a low or critical battery, a full disk, memory pressure and a lost network, stays quiet at night, and writes long CPU spikes to `events.log`. Needs Linux with `notify-send`.

From the repository root:

```bash
go run ./cmd/copx test examples/laptop-guard   # check the rules, nothing is sent
go run ./cmd/copx run examples/laptop-guard    # watch this machine, Ctrl+C to stop
```

It only notifies and writes its log; it changes nothing on the system.

| File | What it shows |
|---|---|
| `rules/guard.copx` | priorities, `FOR`, a policy |
| `contexts/laptop.copx` | types of your own sources |
| `disk.sh`, `power.sh` | a source is any program that prints JSON |
| `copx.toml` | an action is any command; a shared `resource` resolves conflicts |
| `tests/guard.copx` | checking rules without waiting for the battery to drain |

To try a warning right away, lower a threshold, for example `disk.used_percent > 10`, and run it during the day.

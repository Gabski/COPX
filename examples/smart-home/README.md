# Smart home demo

Sensors and devices are simulated, so it runs anywhere with `sh` and finishes in about 15 seconds. From the repository root:

```bash
go run ./cmd/copx run examples/smart-home -t 16
go run ./cmd/copx test examples/smart-home
```

| Scene | What it shows |
|---|---|
| The window stays open | `FOR`, and a higher priority switching the heating off |
| The window is closed again | the overridden rule taking over again |
| The doorbell rings while the baby sleeps | a policy blocking the speaker, the phone still notified |
| Everyone leaves | a transaction failing on the alarm and being undone |

The `ERROR action failed` line in the last scene is expected: it is the failure that triggers the compensation.

Edit `scenario.jsonl` to play your own situation.

# AI agent demo

COPX rules that steer an AI agent: what it loads into its context, which model it uses and what it may do. The session and the effects are **simulated**: no model is called.

From the repository root:

```bash
go run ./cmd/copx run examples/ai-agent -t 14
go run ./cmd/copx test examples/ai-agent
```

| Situation | What the rules do |
|---|---|
| The task changes | save notes, clear the context, load what the new task needs |
| The context window fills up | compact it |
| Tests keep failing | switch to a larger model |
| The budget runs low | switch to a small model, warn the user, start no subagents |
| A secret is in the context | switch web search off |

To drive a real agent, replace `agent.sh` with a program that prints the state of your session as JSON, and the `echo` commands in `copx.toml` with programs that apply the changes.

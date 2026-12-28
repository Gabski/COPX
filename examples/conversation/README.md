# Conversation demo

A chat goes by, and COPX rules act as the context of a mind: what it keeps, what slips away, what comes back and how it feels. The conversation is scripted and no AI model is used: topics are found by words in the message.

From the repository root:

```bash
go run ./cmd/copx run examples/conversation -t 20
go run ./cmd/copx run examples/conversation -ui    # watch it in the browser
go run ./cmd/copx test examples/conversation
```

| In the mind | In COPX |
|---|---|
| hearing | the `talk` source gives one message at a time |
| attention | rules with `contains` pick the topic |
| long-term memory | `REMEMBER exam_note = talk.message` |
| working memory | `REMEMBER ... FORGET AFTER 10s` |
| recall | `KNOWN` the note, `NOT KNOWN` that it is in mind |
| mood | a remembered value that other rules act on |

Memory lasts as long as the program runs. Edit `conversation.jsonl` to say something else.

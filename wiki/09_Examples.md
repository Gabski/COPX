# 💡 Examples

## Laptop guard
A working program in [`examples/laptop-guard`](../examples/laptop-guard): desktop notifications about battery, disk, memory and network, with a night-time policy and tests.

> **Planned.** The interpreter does not run this yet. See [Language](02_Language.md) for what works.

## Screen-to-Code
```copx
TRANSACTION ScreenToCode:
  TRY:
    ai.structured_generate(model:"gpt-4.1", image_path:ctx.input.upload.file, schema:"ScreenToCode", timeout:30s) ENFORCING PRIVACY
    fs.write_files(json_result:"$LAST_ACTION_RESULT")
  COMPENSATE:
    fs.cleanup_dir(path:ctx.project.out_dir)

RULE RunScreenToCode PRIORITY 80:
  WHEN ctx.user.intent == screen_to_code AND ctx.system.network == online
  DO ScreenToCode WITH retry { attempts:3, backoff:"exp", base:2s }
```
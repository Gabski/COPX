#!/bin/sh
# Says the next line of the conversation, one per reading.
# The parent process id makes every `copx run` start from the top.
read -r run line 2>/dev/null < .step
[ "$run" = "$PPID" ] || line=0
[ "$line" -lt "$(wc -l < conversation.jsonl)" ] && line=$((line + 1))
echo "$PPID $line" > .step
sed -n "${line}p" conversation.jsonl

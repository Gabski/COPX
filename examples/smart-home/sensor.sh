#!/bin/sh
# Prints the next line of the scenario, then stays on the last one.
# The parent process id makes every `copx run` start from the top.
read -r run line 2>/dev/null < .step
[ "$run" = "$PPID" ] || line=0
[ "$line" -lt "$(wc -l < scenario.jsonl)" ] && line=$((line + 1))
echo "$PPID $line" > .step
sed -n "${line}p" scenario.jsonl

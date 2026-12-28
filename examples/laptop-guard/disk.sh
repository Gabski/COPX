#!/bin/sh
# Usage of the root partition.
df -P / | awk 'NR == 2 { sub("%", "", $5); printf "{\"used_percent\": %d, \"free_gb\": %.1f}\n", $5, $4 / 1048576 }'

#!/bin/sh
# Is the laptop running on battery? A machine without a battery is not.
if grep -qs Discharging /sys/class/power_supply/BAT*/status; then
    echo '{"on_battery": true}'
else
    echo '{"on_battery": false}'
fi

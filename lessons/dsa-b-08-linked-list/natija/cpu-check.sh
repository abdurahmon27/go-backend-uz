#!/usr/bin/env bash
# per-CPU busy % over 2 s from /proc/stat, plus narrow-affinity processes
snap() { awk '/^cpu[0-9]/{idle=$5+$6; t=0; for(i=2;i<=NF;i++) t+=$i; print $1, idle, t}' /proc/stat; }
a=$(snap); sleep ${1:-2}; b=$(snap)
paste <(echo "$a") <(echo "$b") | awk '{printf "%s %d%%  ", $1, 100-100*($5-$2)/($6-$3)} END{print ""}'
for p in $(ps -eo pid --no-headers); do c=$(ps -o comm= -p $p 2>/dev/null); case "$c" in kworker*|ksoftirqd*|migration*|idle_inject*|cpuhp*|rcu*|irq*) continue;; esac
 a=$(taskset -pc $p 2>/dev/null | awk -F': ' '{print $2}'); [ -n "$a" ] && [ "$a" != "0-11" ] && echo "  pinned: $p $a $c"; done
echo "load $(cat /proc/loadavg) queue=$(systemctl --user is-active yt-queue || true)"

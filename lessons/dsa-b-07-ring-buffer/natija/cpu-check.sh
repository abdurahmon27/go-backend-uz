#!/usr/bin/env bash
# CPU bandligi /proc/stat farqi bilan (1 s) va tor affinity'li jarayonlar roʻyxati. bash natija/cpu-check.sh
read_cpu() { awk -v c="cpu$1" '$1==c{idle=$5+$6; t=0; for(i=2;i<=NF;i++) t+=$i; print idle, t}' /proc/stat; }
for c in 2 3; do eval "a$c=\"$(read_cpu $c)\""; done; sleep 1
for c in 2 3; do b=$(read_cpu $c); eval "set -- \$a$c $b"; echo "cpu$c busy $(( 100 - 100*($3-$1)/($4-$2) ))%"; done
echo "narrow-affinity processes:"
for p in $(ps -eo pid --no-headers); do c=$(ps -o comm= -p $p 2>/dev/null); case "$c" in kworker*|ksoftirqd*|migration*|idle_inject*|cpuhp*|rcu*|irq*) continue;; esac
 a=$(taskset -pc $p 2>/dev/null | awk -F': ' '{print $2}'); [ -n "$a" ] && [ "$a" != "0-11" ] && echo "  $p $a $c"; done
echo "load $(cat /proc/loadavg) queue=$(systemctl --user is-active yt-queue || true)"

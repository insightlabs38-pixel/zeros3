#!/usr/bin/env bash
# DF55 F24-005: GETs under a descriptor limit; count status classes and error messages.
set -u; . "$LIB"; rm -rf "$W/store"; : >"$W/serve.log"
start_serve "$W/store" || exit 2
c24 mkbucket -b b >/dev/null
for i in $(seq 60); do head -c $((2000 + i*997)) /dev/urandom >"$W/o"; c24 raw -m PUT -p /b/o$i -body "$W/o" >/dev/null; done
stop_serve
"$ZBIN" serve -store "$W/store" -addr 127.0.0.1:$PORT -access-key "$AK" -secret-key "$SK" -region $REG >>"$W/serve.log" 2>&1 &
SP=$!; echo $SP >"$W/serve.pid"; waitport $PORT; prlimit --pid $SP --nofile=${NOFILE:-40}:${NOFILE:-40}
for r in 1 2 3; do PIDS=(); for i in $(seq 60); do c24 raw -m GET -p /b/o$i >"$W/g.$r.$i" 2>&1 & PIDS+=($!); done; wait "${PIDS[@]}"; done
cat "$W"/g.* | grep -o 'status=[0-9]*' | sort | uniq -c
cat "$W"/g.* | grep -o '<Code>[A-Za-z]*</Code><Message>[^<]*' | sed 's/[0-9a-f]\{8,\}/H/g' | sort | uniq -c | head
stop_serve

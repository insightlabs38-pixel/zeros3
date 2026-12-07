#!/usr/bin/env bash
# F24 harness library: disposable stores, real `zeros3 serve` processes, the
# f24c signed client/oracle, and kill/fault helpers that act only on PIDs this
# library spawned (never on process names). Scratch directories only.
# Requires ZBIN (engine) and W (scratch dir). Optional: PORT, BIN.
set -u
: "${ZBIN:?engine binary}" "${W:?scratch dir}"
BIN=${BIN:-/home/user/bin}
PORT=${PORT:-19400}
mkdir -p "$W"
[ -f "$W/.keys" ] || { r() { od -An -tx1 -N"$1" /dev/urandom | tr -d ' \n'; }
  printf 'AK=AKF24%s\nSK=%s\n' "$(r 6)" "$(r 20)" >"$W/.keys"; chmod 600 "$W/.keys"; }
. "$W/.keys"
REG=us-east-1
EP="http://127.0.0.1:$PORT"
c24() { "$BIN/f24c" -endpoint "$EP" -ak "$AK" -sk "$SK" "$@"; }
waitport() { for _ in $(seq ${2:-400}); do curl -s -o /dev/null "http://127.0.0.1:$1/" && return 0; sleep 0.05; done; return 1; }
portfree() { ! curl -s -o /dev/null "http://127.0.0.1:$1/"; }
# start_serve STORE [extra serve args...]  (records PID in $W/serve.pid)
start_serve() {
  local st=$1; shift
  portfree $PORT || { echo "port $PORT busy (stray process)" >&2; return 1; }
  "$ZBIN" serve -store "$st" -addr 127.0.0.1:$PORT -access-key "$AK" -secret-key "$SK" -region $REG "$@" >>"$W/serve.log" 2>&1 &
  echo $! >"$W/serve.pid"
  waitport $PORT || { echo "serve did not come up" >&2; tail -5 "$W/serve.log" >&2; return 1; }
}
# start_serve_strace STORE STRACE_ARGS... -- SERVE_ARGS...
# strace follows threads (-f); injections act at syscall entry of the PID we spawned.
start_serve_strace() {
  local st=$1; shift
  local sargs=()
  while [ $# -gt 0 ] && [ "$1" != "--" ]; do sargs+=("$1"); shift; done
  [ "${1:-}" = "--" ] && shift
  portfree $PORT || { echo "port $PORT busy (stray process)" >&2; return 1; }
  strace -f -qq -o "$W/strace.out" "${sargs[@]}" "$ZBIN" serve -store "$st" -addr 127.0.0.1:$PORT -access-key "$AK" -secret-key "$SK" -region $REG "$@" >>"$W/serve.log" 2>&1 &
  local sp=$! cp=""
  echo $sp >"$W/strace.pid"
  for _ in $(seq 200); do cp=$(command cat /proc/$sp/task/*/children 2>/dev/null | command tr ' ' '\n' | head -1); [ -n "$cp" ] && break; sleep 0.02; done
  case "$cp" in ''|*[!0-9]*) echo "no traced child ($cp)" >&2; return 1;; esac
  echo $cp >"$W/serve.pid"   # kill/stop act on the engine PID; strace exits with it
  waitport $PORT 600 || { echo "serve (strace) did not come up" >&2; tail -5 "$W/serve.log" >&2; return 1; }
}
# wait_strace: after the traced engine exits, wait for strace to flush and exit
wait_strace() { local sp; sp=$(cat "$W/strace.pid" 2>/dev/null) || return 0
  for _ in $(seq 400); do kill -0 "$sp" 2>/dev/null || break; sleep 0.05; done
  kill -0 "$sp" 2>/dev/null && { echo "strace $sp still running; not waiting" >&2; return 1; }
  wait "$sp" 2>/dev/null; rm -f "$W/strace.pid"; }
alive() { local p; p=$(cat "$W/serve.pid" 2>/dev/null) || return 1; kill -0 "$p" 2>/dev/null; }
# stop_serve: SIGTERM our PID and wait (clean close)
stop_serve() { local p; p=$(cat "$W/serve.pid" 2>/dev/null) || return 0; kill -TERM "$p" 2>/dev/null
  for _ in $(seq 400); do kill -0 "$p" 2>/dev/null || break; sleep 0.05; done
  kill -0 "$p" 2>/dev/null && { kill -KILL "$p" 2>/dev/null; echo "serve needed SIGKILL after TERM" >&2; }
  wait "$p" 2>/dev/null; rm -f "$W/serve.pid"; wait_strace; }
# kill9_serve: SIGKILL our PID (process crash, not power loss)
kill9_serve() { local p; p=$(cat "$W/serve.pid" 2>/dev/null) || return 0; kill -KILL "$p" 2>/dev/null
  for _ in $(seq 200); do kill -0 "$p" 2>/dev/null || break; sleep 0.05; done; wait "$p" 2>/dev/null; rm -f "$W/serve.pid"; wait_strace; }
# wait_dead: wait for our serve PID to exit by itself (strace-injected kill)
wait_dead() { local p; p=$(cat "$W/serve.pid" 2>/dev/null) || return 0
  for _ in $(seq ${1:-600}); do kill -0 "$p" 2>/dev/null || { wait "$p" 2>/dev/null; rm -f "$W/serve.pid"; wait_strace; return 0; }; sleep 0.05; done; return 1; }
alloc() { du -sB1 "$1" 2>/dev/null | cut -f1; }
zv() { "$ZBIN" "$@"; }

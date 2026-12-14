#!/usr/bin/env bash
# DF99 copy of the DF86 lab library (source it). Two real signed `zeros3 serve` endpoints on
# loopback (A source/target, B replication destination), each behind its own
# DF80 netproxy shaper (5 ms kept token credit). Scratch stores and keys only.
# Requires ZB (engine binary under test), W (scratch dir), T (tools dir: netproxy, s3tool).
set -u
: "${ZB:?engine}" "${W:?scratch}" "${T:?tools}"
mkdir -p "$W"
[ -f "$W/.keys" ] || { r() { od -An -tx1 -N"$1" /dev/urandom | tr -d ' \n'; }
  printf 'AK=AKDF86A%s\nSK=%s\nBK=AKDF86B%s\nBSK=%s\n' "$(r 6)" "$(r 20)" "$(r 6)" "$(r 20)" >"$W/.keys"; chmod 600 "$W/.keys"; }
. "$W/.keys"
REG=us-east-1
AP=19410 APX=19411 ACT=19412 BP=19420 BPX=19421 BCT=19422
SARGS=${SARGS:--namespace-projection}
waitport() { for _ in $(seq 400); do curl -s -o /dev/null "http://127.0.0.1:$1/" && return 0; sleep 0.05; done; echo "port $1 not up" >&2; return 1; }
stopp() { local f="$W/$1.pid"; [ -f "$f" ] || return 0; kill "$(cat "$f")" 2>/dev/null; for _ in $(seq 200); do kill -0 "$(cat "$f")" 2>/dev/null || break; sleep 0.05; done; rm -f "$f"; }
start_srv() { # NAME PORT AK SK
  "$ZB" serve -store "$W/$1" -addr 127.0.0.1:$2 -access-key $3 -secret-key $4 -region $REG $SARGS >>"$W/$1.log" 2>&1 & echo $! >"$W/$1.pid"; waitport $2; }
start_px() { # NAME LISTEN CONTROL UPSTREAMPORT
  "$T/netproxy" -listen 127.0.0.1:$2 -control 127.0.0.1:$3 -upstream http://127.0.0.1:$4 -log "$W/$1.jsonl" >>"$W/$1.log" 2>&1 & echo $! >"$W/$1.pid"; waitport $3; }
setnet() { # CONTROLPORT LABEL RTT MBIT
  curl -sS -X POST "http://127.0.0.1:$1/set" -d "{\"label\":\"$2\",\"rtt_ms\":$3,\"up_mbit\":$4,\"down_mbit\":$4,\"jitter_ms\":0,\"rules\":[]}" >/dev/null; }
nets() { setnet $ACT "$1" $2 $3; setnet $BCT "$1" $2 $3; }
stop_all() { stopp a; stopp b; stopp pa; stopp pb; }
fresh() { stop_all; rm -rf "$W/a" "$W/b" "$W"/pa.jsonl "$W"/pb.jsonl; start_srv a $AP $AK $SK; start_srv b $BP $BK $BSK; start_px pa $APX $ACT $AP; start_px pb $BPX $BCT $BP
  sa mkbucket b; sb mkbucket c; nets idle 0 0; }
restart_srv() { stopp a; stopp b; start_srv a $AP $AK $SK; start_srv b $BP $BK $BSK; }
sa() { "$T/s3tool" -endpoint http://127.0.0.1:$AP -ak $AK -sk $SK "$@"; }
sb() { "$T/s3tool" -endpoint http://127.0.0.1:$BP -ak $BK -sk $BSK "$@"; }
cpu() { awk '{print $14+$15}' /proc/$(cat "$W/$1.pid")/stat; }
hwm() { awk '/VmHWM/{print $2}' /proc/$(cat "$W/$1.pid")/status; }
lines() { [ -f "$W/$1.jsonl" ] && wc -l <"$W/$1.jsonl" || echo 0; }
# step LABEL RTT MBIT -- CMD...: run CMD shaped, print one JSON receipt line.
step() {
  local label=$1 rtt=$2 mbit=$3; shift 4
  sleep 1.2; local la=$(lines pa) lb=$(lines pb) ca=$(cpu a) cb=$(cpu b)
  nets "$label" $rtt $mbit
  python3 -I "$T/meas.py" "$W/step.meas" -- "$@" >/dev/null 2>"$W/step.err"; local rc=$?
  nets idle 0 0; sleep 1.2
  python3 -I - "$W" "$label" $la $lb $(( $(cpu a) - ca )) $(( $(cpu b) - cb )) $(hwm a) $(hwm b) $rc <<'PY'
import json, sys, collections
w, label, la, lb, ca, cb, ha, hb, rc = sys.argv[1:10]
r = json.load(open(w + "/step.meas")); r.pop("cmd", None)
r = {"label": label, **r, "srvA_cpu_s": int(ca) / 100, "srvB_cpu_s": int(cb) / 100, "srvA_hwm_kb": int(ha), "srvB_hwm_kb": int(hb)}
for side, skip in (("pa", int(la)), ("pb", int(lb))):
    req = up = down = 0; by = collections.Counter()
    try:
        for i, l in enumerate(open(f"{w}/{side}.jsonl")):
            if i < skip: continue
            d = json.loads(l); req += 1; up += d.get("req_b", 0); down += d.get("resp_b", 0)
            p = d["path"]; by["/".join(p.split("/")[:4]) if p.startswith("/_zeros3") else "s3:" + d["m"]] += 1
    except FileNotFoundError: pass
    r[side] = {"req": req, "up_b": up, "down_b": down, "by": dict(by)}
print(json.dumps(r))
PY
  [ $rc = 0 ] || { echo "step $label rc=$rc" >&2; tail -5 "$W/step.err" >&2; }
}

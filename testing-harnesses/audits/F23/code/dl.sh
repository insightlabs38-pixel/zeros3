#!/usr/bin/env bash
# dl.sh: dependency lane. Two versions of two objects (an ELF executable and a source tar);
# OPT=archive runs `authority optimize -archive -apply`, which stores each historical version as a
# delta against the current one (the plan is in optimize.out); OPT=mixed runs the default profile
# (read-cost gates on); OPT=none leaves both as chunks.
# Everything is then tiered cold, offloaded and managed, and read cold through zeros3 serve under r80,
# so a historical read needs the delta and its base remotely. Probes read the historical version
# (versionId) and the current one; requests, dependency rounds (rounds.py) and bytes per read.
# Variants: ZBIN (default incumbent), V label. Receipts: $W/dl/*.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
ZBIN=${ZBIN:-/home/user/bin/zeros3}; OPT=${OPT:-archive}; W=${W:-/home/user/f23w/dl-$OPT}; SETS=${SETS:-/home/user/f23w/sets}
case $OPT in archive) BPORT=19500 PPORT=19501 CPORT=19502 LPORT=19503 ;; none) BPORT=19520 PPORT=19521 CPORT=19522 LPORT=19523 ;;
  mixed) BPORT=19540 PPORT=19541 CPORT=19542 LPORT=19543 ;; *) echo "OPT must be archive, mixed or none" >&2; exit 2 ;; esac
source "$HERE/f23lib.sh"
O=$W/dl; mkdir -p "$O"
if [ ! -d "$W/store.offloaded" ]; then
  stray_guard || exit 1
  rm -rf "$W/store" "$W/backend"; mkdir -p "$W/store"; start_backend; start_proxy; setnet unshaped 0 0 0
  python3 -I - "$SETS" "$O" <<'PY2'
import json, sys
sets, o = sys.argv[1], sys.argv[2]
keys = {'bin/link', 'src/cmd-compile-internal-ssa.tar'}
v1 = [l for l in open(sets + '/dev/manifest.jsonl') if json.loads(l)['key'] in keys]
v2 = [l for l in open(sets + '/dev2/delta.jsonl') if json.loads(l)['key'] in keys]
open(o + '/v1.jsonl', 'w').writelines(v1); open(o + '/v2.jsonl', 'w').writelines(v2)
PY2
  start_local
  lg mkbucket -manifest "$O/v2.jsonl" -bucket b >/dev/null
  lg put -manifest "$O/v1.jsonl" -bucket b -lane dl-v1 -out "$O/put-v1.jsonl"
  lg put -manifest "$O/v2.jsonl" -bucket b -lane dl-v2 -out "$O/put-v2.jsonl"
  stopp local
  for k in bin/link src/cmd-compile-internal-ssa.tar; do "$ZBIN" versions -store "$W/store" -bucket b -key "$k" -json >"$O/versions-${k##*/}.json"; done
  python3 -I - "$O" <<'PY2'
import json, sys, glob
o = sys.argv[1]
hist = {}
for f in glob.glob(o + '/versions-*.json'):
    for v in json.load(open(f)):
        if v['status'] == 'historical':
            hist[v['size']] = v['version_id']
out = []
for l in open(o + '/v1.jsonl'):
    d = json.loads(l); d['version'] = hist[d['size']]; out.append(json.dumps(d) + '\n')
open(o + '/hist.jsonl', 'w').writelines(out)
PY2
  if [ "$OPT" != none ]; then
    prof=; [ "$OPT" = archive ] && prof=-archive   # mixed: the default optimize profile with its read gates
    t0=$(date +%s.%N)
    "$ZBIN" authority optimize -store "$W/store" -bucket b $prof -apply >"$O/optimize.out" 2>"$O/optimize.err"
    echo "{\"rc\": $?, \"wall_s\": $(echo "$(date +%s.%N) - $t0" | bc)}" >"$O/optimize.time"
    "$ZBIN" authority optimize -store "$W/store" -bucket b $prof >"$O/optimize-after.out" 2>&1
  fi
  for sc in current history; do "$ZBIN" tier policy set -store "$W/store" -scope $sc -bucket b -tier cold -json >/dev/null 2>>"$O/policy.err"; done
  "$ZBIN" tier rebalance -store "$W/store" -apply -offload=false -json >"$O/rebalance.json"
  "$ZBIN" remote init -store "$W/store" -endpoint "http://127.0.0.1:$PPORT" -bucket f23remote -prefix f23 -region $REG >/dev/null
  "$ZBIN" remote offload -store "$W/store" -apply -json -bundle-below 1048576 >"$O/offload.json"
  "$ZBIN" remote manage -store "$W/store" -init -apply >/dev/null
  "$ZBIN" remote manage -store "$W/store" -release-hold -confirm-no-unmanaged-copies -apply >/dev/null
  "$ZBIN" remote status -store "$W/store" -json >"$O/remote-status.json"
  stopp proxy; stopp backend
  cp -a "$W/store" "$W/store.offloaded"; cp -a "$W/backend" "$W/backend.offloaded"
fi
fresh() { stopp local; stopp proxy; stopp backend; rm -rf "$W/store" "$W/backend"; cp -a "$W/store.offloaded" "$W/store"; cp -a "$W/backend.offloaded" "$W/backend"; start_backend; start_proxy; }
V=${V:-INC}
# one proxy log per probe pass, so a rerun never mixes requests under the same labels
[ -s "$W/proxy.jsonl" ] && mv "$W/proxy.jsonl" "$W/proxy.$(date +%s).jsonl"
for probe in hist-whole hist-sparse hist-clustered cur-whole cur-sparse; do
  tag="dl-$OPT-$V-$probe"; fresh; m=$O/v2.jsonl
  if [ "${probe%%-*}" = hist ]; then
    # serve has no versionId reads (section 7c): make the historical version current with the native
    # restore command (its own requests are labelled $tag-restore), then read it through serve.
    setnet "$tag-restore" 80 100 100 0; m=$O/v1.jsonl
    python3 -I -c "import json,sys; [print(json.loads(l)['key'], json.loads(l)['version']) for l in open(sys.argv[1])]" "$O/hist.jsonl" |
      while read -r k id; do "$ZBIN" restore -store "$W/store" -bucket b -key "$k" -version "$id" >>"$O/$tag.restore.out" 2>&1 || echo "restore_rc=$? $k" >>"$O/$tag.restore.out"; done
  fi
  start_local; setnet "$tag" 80 100 100 0
  case ${probe#*-} in
    whole) lg read -manifest "$m" -bucket b -lane $tag -mode whole -conc 1 -gap 400ms -out "$O/$tag.ops.jsonl" >"$O/$tag.check" ;;
    sparse) lg read -manifest "$m" -bucket b -lane $tag -mode sparse -len 4096 -count 30 -conc 1 -gap 400ms -seed 7 -out "$O/$tag.ops.jsonl" >"$O/$tag.check" ;;
    clustered) lg read -manifest "$m" -bucket b -lane $tag -mode clustered -len 4096 -count 12 -conc 1 -gap 400ms -seed 7 -out "$O/$tag.ops.jsonl" >"$O/$tag.check" ;;
  esac
  echo "read_rc=$?" >>"$O/$tag.check"; setnet idle 0 0 0; grep VmHWM /proc/$(cat $W/local.pid)/status >>"$O/$tag.check"; stopp local; sleep 1.2
  python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$tag" >"$O/$tag.trace"
  python3 -I "$HERE/rounds.py" "$W/proxy.jsonl" "$tag" >"$O/$tag.rounds"
  [ "${probe%%-*}" = hist ] && python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$tag-restore" >"$O/$tag.restore.trace"
  python3 -I "$HERE/lgsum.py" "$O/$tag.ops.jsonl" >"$O/$tag.sum"; gzip -f "$O/$tag.ops.jsonl"
  echo "$tag $(tr '\n' ' ' <"$O/$tag.check" | cut -c1-120) $(tail -1 "$O/$tag.rounds")"
done
stop_all

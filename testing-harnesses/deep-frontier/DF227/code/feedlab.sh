#!/usr/bin/env bash
# A consumer of the change feed (DF224) over a real history, by the command line. feedlab.sh ZEROS3 GITDIR   (raw/feedlab.txt)
# Producer (nsproducer.py): django's tree at 2024-01-01 put file by file (generation 1), then every first-parent commit to
# 2025-01-01 as one transaction of puts and deletes (generation 2). Consumer: each key's current object, kept in a tree.
# Routes to generation 2: the consumer of generation 1 follows the feed (incremental); a new consumer takes a snapshot
# (rebuild); a listing of the bucket (what a client without a feed does). Independent check: checkns.py against git.
set -euo pipefail
Z=$1 G=$2 C=$(cd "$(dirname "$0")" && pwd) L=$(mktemp -d) P=9429
export AWS_ACCESS_KEY_ID=labkey AWS_SECRET_ACCESS_KEY=labsecretkey0123 NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
U=http://127.0.0.1:$P PIDS=()
trap 'kill ${PIDS[@]} 2>/dev/null || true; rm -rf "$L"' EXIT
t0() { T0=$(date +%s.%N); }
t1() { python3 -c "import sys; print(round(float(sys.argv[2]) - float(sys.argv[1]), 3))" "$T0" "$(date +%s.%N)"; }
get() { python3 -c "import json,sys; x=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
serve() { "$Z" serve -store "$1" -addr 127.0.0.1:$2 >>"$L/log.$2" 2>&1 & PIDS+=($!); for _ in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:$2 && return; sleep 0.05; done; }
uuid() { python3 -c 'import uuid; print(uuid.uuid4())'; }
run() { local t=$1; shift
  t0; local r; r=$("$Z" consume run -endpoint $U -tree $t "$@" changes:s3://dj); local s=$(t1)
  echo "$r" | python3 -c "import json,sys; x=json.load(sys.stdin); f=x['feed']; c=x['counts']; print(json.dumps({'s': $s, 'from': x['from'], 'through': x['offset'], 'generation': x['generation'], 'events': c['lines'], 'keys': c['keys'], 'requests': f['requests'], 'snapshots': f['snapshots'], 'read_kb': round(f['bytes']/1e3, 1), 'files_written': x['shards_written'], 'sent_kb': round(x['batch_bytes']/1e3, 1)}))"
}
export_tree() { rm -rf "$2"; "$Z" tree export -endpoint $U -out "$2" $1 >/dev/null; }
A=$(git -C "$G" rev-list -1 --first-parent --before=2024-01-01 main)
B=$(git -C "$G" rev-list -1 --first-parent --before=2025-01-01 main)
serve $L/s $P; python3 "$C/mb.py" 127.0.0.1:$P dj
echo "generation 1 (put file by file): $(python3 "$C/nsproducer.py" 127.0.0.1:$P "$G" dj '' $A)"
T=$(uuid)
echo "consumer of generation 1 (snapshot, then the feed): $(run $T)"
echo "generation 2 (a transaction per commit): $(python3 "$C/nsproducer.py" 127.0.0.1:$P "$G" dj $A $B)"
for i in 1 2 3; do
  F=$("$Z" tree fork -endpoint $U -gen 1 $T | get 'x.get("root", x)["tree"]')
  echo "incremental $i (fork of the generation-1 consumer, the feed): $(run $F)"
  [ $i = 1 ] && { F=$("$Z" tree fork -endpoint $U -gen 1 $T | get 'x.get("root", x)["tree"]'); echo "incremental A/A: $(run $F)"; }
  N=$(uuid); echo "rebuild $i (a new consumer: a snapshot): $(run $N)"
  t0; n=$(python3 -c "
import sys, xml.etree.ElementTree as E; sys.path.insert(0, '$C'); from s3sig import S3
s, tok, keys = S3('127.0.0.1:$P'), '', 0
while True:
    st, _, b = s.req('GET', '/dj', 'list-type=2&max-keys=1000' + ('&continuation-token=' + tok if tok else ''))
    r = E.fromstring(b); x = {e.tag.split('}')[-1]: e for e in r}
    keys += sum(1 for e in r if e.tag.endswith('Contents'))
    tok = x['NextContinuationToken'].text if 'NextContinuationToken' in x else ''
    if 'IsTruncated' not in x or x['IsTruncated'].text != 'true': break
print(keys, s.requests, round(s.down/1e3, 1))"); echo "listing $i (keys, requests, KB): $n in $(t1) s"
done
echo "the consumer itself, to generation 2: $(run $T)"
C3=$(git -C "$G" rev-list -1 --first-parent --before=2025-01-08 main)
echo "generation 3, one week (a transaction per commit): $(python3 "$C/nsproducer.py" 127.0.0.1:$P "$G" dj $B $C3)"
for i in 1 2 3; do
  F=$("$Z" tree fork -endpoint $U $T | get 'x.get("root", x)["tree"]')
  echo "one week, incremental $i: $(run $F)"
  N=$(uuid); echo "one week, rebuild $i: $(run $N)"
done
B=$C3
"$Z" consume run -endpoint $U -tree $T changes:s3://dj >/dev/null
t0; "$Z" consume check -endpoint $U -tree $T | get '{k: x[k] for k in ("equal", "files", "offset")}'; echo "consume check against a snapshot: $(t1) s"
export_tree $T $L/inc; export_tree $N $L/reb
python3 "$C/checkns.py" "$G" $B $L/inc $L/reb
echo "== the feed's retained history and the store"
"$Z" changes status -endpoint $U 2>/dev/null | get '{k: x[k] for k in x}' || true
du -sb $L/s | awk '{printf "store %.1f MB\n", $1/1e6}'

#!/usr/bin/env bash
# A consumer of a real history, by the command line. lab.sh ZEROS3 GITDIR   (raw/lab.txt)
# Producer: the events of django's first-parent history (gitevents.py) appended to a stream, up to 2024-01-01 (generation 1),
# then to 2025-01-01 with 2% of generation 1 sent again (generation 2). Consumer: the latest change of each path.
# Routes: the state of generation 1 plus the suffix (incremental), a new consumer from the start (rebuild), a consumer that
# does not know operation IDs (control). Independent check: check.py against git. Then a capture sent to a second server.
set -euo pipefail
Z=$1 G=$2 C=$(cd "$(dirname "$0")" && pwd) L=$(mktemp -d) P=9427 Q=9428
export AWS_ACCESS_KEY_ID=labkey AWS_SECRET_ACCESS_KEY=labsecretkey0123 NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
U=http://127.0.0.1:$P V=http://127.0.0.1:$Q PIDS=()
trap 'kill ${PIDS[@]} 2>/dev/null || true; rm -rf "$L"' EXIT
t0() { T0=$(date +%s.%N); }
t1() { python3 -c "import sys; print(round(float(sys.argv[2]) - float(sys.argv[1]), 3))" "$T0" "$(date +%s.%N)"; }
get() { python3 -c "import json,sys; x=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
mb() { du -sb "$1" | awk '{printf "%.2f", $1/1e6}'; }
serve() { "$Z" serve -store "$1" -addr 127.0.0.1:$2 >>"$L/log.$2" 2>&1 & PIDS+=($!); for _ in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:$2 && return; sleep 0.05; done; }
uuid() { python3 -c 'import uuid; print(uuid.uuid4())'; }
RULE="-key key -id id -time t -time-format unix -delete op=delete"
run() { # run ENDPOINT TREE [flags]: one consumer run, its result as one line
  local e=$1 t=$2; shift 2
  t0; local r; r=$("$Z" consume run -endpoint $e -tree $t "$@" s3://lab/django); local s=$(t1)
  echo "$r" | python3 -c "import json,sys; x=json.load(sys.stdin); r=x['read']; print(json.dumps({'s': $s, 'from': x['from'], 'offset': x['offset'], 'generation': x['generation'], 'lines': x['counts']['lines'], 'duplicates': x['counts']['duplicates'], 'late': x['counts']['late'], 'keys': x['counts']['keys'], 'read_mb': round((r['data_bytes']+r['index_bytes']+r['catalog_bytes'])/1e6, 3), 'requests': r['requests'], 'shards_written': x['shards_written'], 'batch_kb': round(x['batch_bytes']/1e3, 1)}))"
}
check() { rm -rf "$L/x"; "$Z" tree export -endpoint $1 -out "$L/x" $2 >/dev/null; python3 "$C/check.py" "$G" "$3" "$L/x"; }

A=$(git -C "$G" rev-list -1 --first-parent --before=2024-01-01 main)
B=$(git -C "$G" rev-list -1 --first-parent --before=2025-01-01 main)
python3 "$C/gitevents.py" "$G" '' $A > "$L/g1"
python3 "$C/gitevents.py" "$G" $A $B > "$L/g2"
python3 -c "import random,sys; r=random.Random(227); l=open(sys.argv[1]).readlines(); sys.stdout.writelines(r.sample(l, len(l)//50))" "$L/g1" >> "$L/g2"
echo "{\"generation_1\": \"$A\", \"lines\": $(wc -l <"$L/g1"), \"mb\": $(mb "$L/g1"), \"generation_2\": \"$B\", \"lines_2\": $(wc -l <"$L/g2"), \"mb_2\": $(mb "$L/g2")}"

serve $L/s1 $P; serve $L/s2 $Q
python3 "$C/mb.py" 127.0.0.1:$P lab; python3 "$C/mb.py" 127.0.0.1:$Q lab
t0; "$Z" stream append -endpoint $U -time t -series key -time-format unix -segment-bytes 4194304 "$L/g1" s3://lab/django >/dev/null; echo "{\"step\": \"append generation 1\", \"s\": $(t1)}"
T=$(uuid)
echo "== consumer, generation 1"; run $U $T $RULE
GEN1=$("$Z" tree show -endpoint $U $T | get 'x["generation"]')
check $U $T $A
t0; "$Z" stream append -endpoint $U "$L/g2" s3://lab/django >/dev/null; echo "{\"step\": \"append generation 2\", \"s\": $(t1)}"

echo "== incremental and rebuild, interleaved: fork of the generation-1 state + suffix / a new consumer from 0 (3 rounds; first round A/A of incremental)"
for i in 1 2 3; do
  F=$("$Z" tree fork -endpoint $U -gen $GEN1 $T | get 'x.get("root", x)["tree"]')
  echo "incremental $i: $(run $U $F)"
  if [ $i = 1 ]; then F=$("$Z" tree fork -endpoint $U -gen $GEN1 $T | get 'x.get("root", x)["tree"]'); echo "incremental A/A: $(run $U $F)"; fi
  echo "rebuild $i: $(run $U $(uuid) $RULE)"
done
echo "== the consumer itself goes on; check against git; check by replay"
run $U $T
check $U $T $B
t0; "$Z" consume check -endpoint $U -tree $T | get '{k: x[k] for k in ("equal", "files", "offset")}'; echo "{\"step\": \"consume check (replay from 0)\", \"s\": $(t1)}"
echo "== control: no operation IDs (duplicates applied again)"
N=$(uuid); run $U $N -key key -time t -time-format unix -delete op=delete >/dev/null; check $U $N $B || true
echo "== control: order by time (author times are late in a first-parent history)"
N=$(uuid); run $U $N $RULE -order time; check $U $N $B || true

echo "== storage"
"$Z" stream status -endpoint $U s3://lab/django | get '{k: x[k] for k in x if k in ("start", "end", "closed_segments", "open_segment")}' || true
"$Z" tree show -endpoint $U $T | get '{k: x[k] for k in ("generation", "files", "bytes")}'
"$Z" tree generations -endpoint $U $T | get 'len(x) if isinstance(x, list) else x' || true

echo "== a capture of stream and consumer, sent to a second server; the copy goes on there"
t0; CAP=$("$Z" capture create -endpoint $U -name lab log=s3://lab/django consumer=tree:$T | get 'x["series"]'); echo "{\"step\": \"capture\", \"s\": $(t1)}"
t0; "$Z" capture send -from $U -to $V $CAP | get '{k: x[k] for k in x if k in ("bytes", "wire", "members")}' || true; echo "{\"step\": \"capture send\", \"s\": $(t1)}"
SNAP=$("$Z" capture show -endpoint $V $CAP | get '[m["id"] for m in x["members"] if m["name"] == "log"][0]')
t0; "$Z" snapshot restore -endpoint $V $SNAP s3://lab/django >/dev/null; echo "{\"step\": \"snapshot restore of the stream at the second server\", \"s\": $(t1)}"
C3=$(git -C "$G" rev-parse main)
python3 "$C/gitevents.py" "$G" $B $C3 > "$L/g3"
echo "{\"generation_3\": \"$C3\", \"lines\": $(wc -l <"$L/g3")}"
"$Z" stream append -endpoint $V "$L/g3" s3://lab/django >/dev/null
echo "second server: $(run $V $T)"
check $V $T $C3
t0; "$Z" consume check -endpoint $V -tree $T | get '{k: x[k] for k in ("equal", "files", "offset")}'; echo "{\"step\": \"consume check at the second server\", \"s\": $(t1)}"
echo "== retention at the first server: the consumer at its end needs nothing it dropped; one at generation 1 meets a gap"
"$Z" stream retain -endpoint $U -keep-bytes 8000000 s3://lab/django | get '{k: x[k] for k in x}'
run $U $T
F=$("$Z" tree fork -endpoint $U -gen 1 $T | get 'x.get("root", x)["tree"]')
"$Z" consume run -endpoint $U -tree $F s3://lab/django 2>&1 | cut -c1-160 || true
echo "with -resync: $(run $U $F -resync)"
"$Z" consume show -endpoint $U -tree $F | get '{"gaps": x["gaps"], "origin": x["origin"]}'
"$Z" consume check -endpoint $U -tree $F 2>&1 | cut -c1-120 || true
N=$(uuid); echo "a new consumer of what is left: $(run $U $N $RULE)"
"$Z" consume check -endpoint $U -tree $N | get '{k: x[k] for k in ("equal", "origin", "offset")}'
echo "== stores (MB on disk, unsettled): first, second"
echo "$(mb $L/s1) $(mb $L/s2)"

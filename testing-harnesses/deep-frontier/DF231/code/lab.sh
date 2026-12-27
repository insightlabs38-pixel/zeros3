#!/usr/bin/env bash
# One owner's tree between two servers (DF231), by the command line. lab.sh ZEROS3 GITDIR REV1 REV2   (raw/lab.txt)
# A: the team's tree, generation 1 = git archive of REV1, generation 2 = REV2. B: holds REV1 as objects of a bucket nobody owns
# (what the store keeps for others). Arms, each into a fresh B: the store's address (store), the owner's prefix at both ends
# (owner). Then generation 2 against generation 1. Independent check: the tree exported at B equals git's archive (diff -r).
set -euo pipefail
Z=$1 G=$2 R1=$3 R2=$4 L=$(mktemp -d)
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1 AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
MB=$(cd "$(dirname "$0")/../../DF227/code" && pwd)/mb.py
PIDS=()
trap 'kill ${PIDS[@]} 2>/dev/null || true; rm -rf "$L"' EXIT
t0() { T0=$(date +%s.%N); }
t1() { python3 -c "import sys; print(round(float(sys.argv[2]) - float(sys.argv[1]), 3))" "$T0" "$(date +%s.%N)"; }
get() { python3 -c "import json,sys; x=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
serve() { "$Z" serve -store "$1" -addr 127.0.0.1:$2 >>"$L/log.$2" 2>&1 & PIDS+=($!); for _ in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:$2 && return; sleep 0.05; done; }
mkdir -p "$L/r1" "$L/r2"
git -C "$G" archive $R1 | tar -x -C "$L/r1"; git -C "$G" archive $R2 | tar -x -C "$L/r2"
echo "data: $(du -sb "$L/r1" | cut -f1) and $(du -sb "$L/r2" | cut -f1) bytes, $(find "$L/r1" -type f | wc -l) / $(find "$L/r2" -type f | wc -l) files"
A=http://127.0.0.1:9431
serve "$L/a" 9431
"$Z" owner create -endpoint $A team >/dev/null
TREE=$("$Z" tree import -endpoint $A "$L/r1" | get 'x.get("root", x)["tree"]')
"$Z" owner adopt -endpoint $A team tree:$TREE >/dev/null
P=9432
for arm in store owner store owner store owner; do
  B=http://127.0.0.1:$P; serve "$L/b$P" $P
  "$Z" owner create -endpoint $B team >/dev/null
  python3 "$MB" 127.0.0.1:$P others; "$Z" sync -endpoint $B "$L/r1" s3://others/r1 >/dev/null
  from=$A to=$B; [ $arm = owner ] && from=$A/_zeros3/owner/team to=$B/_zeros3/owner/team
  t0; r=$("$Z" transfer -from $from -to $to -tree $TREE -gen 1); s=$(t1)
  echo "$arm gen 1: $(echo "$r" | python3 -c "import json,sys; x=json.load(sys.stdin); print(json.dumps({'s': $s, 'status': x['status'], 'chunks': x['chunks_sent'], 'MB_sent': round(x['bytes_sent']/1e6, 2), 'rounds': x['rounds']}))")"
  if [ $P = 9432 ]; then "$Z" tree sync -endpoint $A "$L/r2" $TREE >/dev/null; fi
  t0; r=$("$Z" transfer -from $from -to $to -tree $TREE -gen 2); s=$(t1)
  echo "$arm gen 2: $(echo "$r" | python3 -c "import json,sys; x=json.load(sys.stdin); print(json.dumps({'s': $s, 'base': x.get('base_generation'), 'chunks': x['chunks_sent'], 'MB_sent': round(x['bytes_sent']/1e6, 2), 'rounds': x['rounds']}))")"
  rm -rf "$L/out"; "$Z" tree export -endpoint $to -out "$L/out" $TREE >/dev/null
  diff -r "$L/r2" "$L/out" >/dev/null && echo "$arm: export at B equals git archive $R2" || echo "$arm: DIFFERS"
  P=$((P+1))
done

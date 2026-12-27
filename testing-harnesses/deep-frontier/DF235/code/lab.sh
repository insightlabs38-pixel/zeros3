#!/usr/bin/env bash
# DF235 lab: one store lost, recovered from an archive on damaged media. lab.sh ZEROS3 GITDIR REV1 REV2 REV3   (raw/lab.txt)
# Source: bucket code (versions shown, a rule), its three generations synced from git archives of the revisions; a file tree with
# a generation each; a snapshot each; an owner of the bucket; a tier policy; protection beside the store. Incumbent: archive of
# every root (-all and -scope do not go together: the bucket's history with its snapshots, the trees by @all), its recovery file (RS, 16+2), a copy on "media"; the copy is damaged and repaired, then
# imported into a fresh store. Integrated: the same, plus a plan taken from the serving store, and `recovery run`. Both are
# checked against the plan; independently, the tree is exported and compared with git, and every version listed and counted.
set -euo pipefail
Z=$1 G=$2 L=$(mktemp -d); shift 2; REVS=("$@")
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1 AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
S3=$(cd "$(dirname "$0")" && pwd)/s3.py RA=$(cd "$(dirname "$0")" && pwd)/readall.py
PIDS=()
trap 'kill ${PIDS[@]} 2>/dev/null || true; rm -rf "$L"' EXIT
t0() { T0=$(date +%s.%N); }
t1() { python3 -c "import sys; print(round(float(sys.argv[2]) - float(sys.argv[1]), 3))" "$T0" "$(date +%s.%N)"; }
get() { python3 -c "import json,sys; x=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
serve() { "$Z" serve -store "$1" -addr 127.0.0.1:$2 >>"$L/log.$2" 2>&1 & PIDS+=($!); for _ in $(seq 400); do curl -s -o /dev/null http://127.0.0.1:$2 && return; sleep 0.05; done; }
stop() { kill ${PIDS[-1]}; wait ${PIDS[-1]} 2>/dev/null || true; unset 'PIDS[-1]'; }
mb() { du -sb "$1" | python3 -c "import sys; print(round(int(sys.stdin.read().split()[0])/1e6, 2))"; }
versions() { python3 "$S3" GET 127.0.0.1:$1 "/code?versions=&max-keys=100000" | python3 -c "import sys,re; b=sys.stdin.read(); print(len(re.findall('<Version>', b)), len(re.findall('<DeleteMarker>', b)))"; }
for r in "${REVS[@]}"; do mkdir -p "$L/git/$r"; git -C "$G" archive "$r" -- zeros3.go docs scripts testdata | tar -x -C "$L/git/$r"; done
echo "data: ${#REVS[@]} revisions, $(du -sb "$L/git/${REVS[0]}" | cut -f1) .. $(du -sb "$L/git/${REVS[-1]}" | cut -f1) bytes, $(find "$L/git/${REVS[-1]}" -type f | wc -l) files"
A=http://127.0.0.1:9535
serve "$L/src" 9535
python3 "$S3" PUT 127.0.0.1:9535 /code >/dev/null
printf '<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>' >"$L/v.xml"
python3 "$S3" PUT 127.0.0.1:9535 "/code?versioning=" "$L/v.xml" >/dev/null
printf '<LifecycleConfiguration><Rule><ID>old</ID><Status>Enabled</Status><Filter><Prefix>docs/</Prefix></Filter><NoncurrentVersionExpiration><NoncurrentDays>90</NoncurrentDays><NewerNoncurrentVersions>2</NewerNoncurrentVersions></NoncurrentVersionExpiration></Rule></LifecycleConfiguration>' >"$L/lc.xml"
python3 "$S3" PUT 127.0.0.1:9535 "/code?lifecycle=" "$L/lc.xml" >/dev/null
TREE=
for r in "${REVS[@]}"; do
  "$Z" sync -endpoint $A -delete "$L/git/$r" s3://code/ >/dev/null 2>&1 || "$Z" sync -endpoint $A "$L/git/$r" s3://code/ >/dev/null
  if [ -z "$TREE" ]; then TREE=$("$Z" tree import -endpoint $A "$L/git/$r" | get 'x.get("root", x)["tree"]'); else "$Z" tree sync -endpoint $A "$L/git/$r" $TREE >/dev/null; fi
  "$Z" snapshot create -endpoint $A s3://code >/dev/null
done
OWN=$("$Z" owner create -endpoint $A team | get 'x["id"]')
"$Z" owner adopt -endpoint $A team bucket:code >/dev/null
stop
"$Z" tier policy set -store "$L/src" -scope history -bucket code -tier warm >/dev/null
"$Z" protect init -store "$L/src" >/dev/null
serve "$L/src" 9535
read SV SM <<<"$(versions 9535)"
echo "source: store $(mb "$L/src") MB, versions $SV, delete markers $SM, tree $TREE"
mkdir -p "$L/media"
t0; "$Z" archive create -endpoint $A -scope s3://code -tree $TREE@all -tree $OWN@all -out "$L/a.zs3a" >/dev/null; ta=$(t1)
t0; "$Z" archive protect -m 2 -out "$L/a.zps" "$L/a.zs3a" >/dev/null; tp=$(t1)
t0; cp "$L/a.zs3a" "$L/a.zps" "$L/media/"; sync; tc=$(t1)
t0; "$Z" recovery plan -store "$L/src" -out "$L/plan.json" "$L/a.zs3a" >"$L/plan.out"; tl=$(t1)
echo "copies: archive $(mb "$L/a.zs3a") MB in $ta s, recovery file $(mb "$L/a.zps") MB in $tp s, copy $tc s; plan $(stat -c %s "$L/plan.json") bytes in $tl s (served store): $(cat "$L/plan.out" | tr -d '\n ')"
for i in 1 2 3; do  # read all current objects: the source
  rm -rf "$L/rd"; echo "read source round $i: $(python3 "$RA" 127.0.0.1:9535 code "$L/rd")"; done
stop
# The store is lost; the media copy has three damaged runs of 64 KiB.
SZ=$(stat -c %s "$L/media/a.zs3a")
for f in 0.2 0.5 0.8; do dd if=/dev/urandom of="$L/media/a.zs3a" bs=65536 count=1 seek=$(python3 -c "print(int($SZ*$f)//65536)") conv=notrunc status=none; done
"$Z" archive verify "$L/media/a.zs3a" >/dev/null 2>&1 && echo "damaged copy verifies (unexpected)" || echo "damaged copy refused by verify"
t0; "$Z" archive repair -out "$L/media/a.fixed" "$L/media/a.zs3a" "$L/media/a.zps" >/dev/null; echo "repair from the recovery file: $(t1) s, $(cmp -s "$L/media/a.fixed" "$L/a.zs3a" && echo exact || echo DIFFERENT)"
t0; "$Z" archive import -store "$L/inc" "$L/media/a.fixed" >/dev/null; ti=$(t1)
"$Z" recovery check -plan "$L/plan.json" -store "$L/inc" >"$L/inc.chk" && ic=same || ic=differs
echo "incumbent import: $ti s, store $(mb "$L/inc") MB; against the plan: $ic: $(get 'x.get("missing"), x.get("different")' <"$L/inc.chk")"
t0; "$Z" recovery run -plan "$L/plan.json" -store "$L/new" "$L/media/a.fixed" >"$L/run.out"; tr=$(t1)
echo "recovery run: $tr s, store $(mb "$L/new") MB, $(get '{k: x.get(k) for k in ("same", "applied", "rehomed_owners", "extra")}' <"$L/run.out")"
ls -d "$L"/new.recovering 2>/dev/null && echo "staging left" || echo "no staging left"
serve "$L/new" 9536
read NV NM <<<"$(versions 9536)"
rm -rf "$L/out"; "$Z" tree export -endpoint http://127.0.0.1:9536 -out "$L/out" $TREE >/dev/null
diff -r "$L/git/${REVS[-1]}" "$L/out" >/dev/null && te=equal || te=DIFFERS
echo "independent: versions $NV/$SV, markers $NM/$SM, tree head export vs git archive ${REVS[-1]}: $te"
"$Z" lifecycle get -endpoint http://127.0.0.1:9536 -bucket code | tr -d '\n ' | head -c 200; echo
"$Z" owner list -endpoint http://127.0.0.1:9536 | get '[(o["name"], o["state"]) for o in x["owners"]]'
for i in 1 2 3; do
  rm -rf "$L/rd"; echo "read recovered round $i: $(python3 "$RA" 127.0.0.1:9536 code "$L/rd")"; done
diff -r "$L/git/${REVS[-1]}" "$L/rd" >/dev/null && echo "objects read back equal git archive ${REVS[-1]}" || echo "objects DIFFER"

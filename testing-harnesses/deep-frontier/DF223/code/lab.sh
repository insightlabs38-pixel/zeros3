#!/usr/bin/env bash
# A release capsule's life on a real project, by the command line. lab.sh ZEROS3 W   (W from make_project.sh)
# Prints one JSON line per step with wall seconds; raw/lab.txt.
set -euo pipefail
Z=$1 W=$2 L=$(mktemp -d) P=9423 Q=9424
export AWS_ACCESS_KEY_ID=labkey AWS_SECRET_ACCESS_KEY=labsecretkey0123 NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
U=http://127.0.0.1:$P V=http://127.0.0.1:$Q
S1=$L/s1 S2=$L/s2 PIDS=()
trap 'kill ${PIDS[@]} 2>/dev/null || true; rm -rf "$L"' EXIT
t0() { T=$(date +%s.%N); }
t1() { python3 -c "import sys; print(round(float(sys.argv[2]) - float(sys.argv[1]), 3))" "$T" "$(date +%s.%N)"; }
step() { echo "{\"step\": \"$1\", \"s\": $2${3:+, $3}}"; }
get() { python3 -c "import json,sys; x=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
mb() { du -sb "$1" | awk '{printf "%.2f", $1/1e6}'; }
serve() { "$Z" serve -store "$1" -addr 127.0.0.1:$2 >>"$L/log.$2" 2>&1 & PIDS+=($!); for _ in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:$2 && return; sleep 0.05; done; }
stop() { kill ${PIDS[-1]}; wait ${PIDS[-1]} || true; unset 'PIDS[-1]'; }
OCI="-dir $L/ocic -raw-releases 0"
MODS=$W/mods/cache/download

echo "== release 1"
t0
SRC=$("$Z" tree import -store $S1 $W/src1 | get 'x["root"]["tree"]')
MOD=$(python3 -c 'import uuid; print(uuid.uuid4())')
"$Z" packages build -store $S1 -create -only-locked -lock app=$W/src1/go.sum $MOD $W/mods >/dev/null
GC=$("$Z" tree import -store $S1 $W/gocache1 | get 'x["root"]["tree"]')
BIN=$("$Z" tree import -store $S1 $W/bin1 | get 'x["root"]["tree"]')
step "tree import: sources, cache, program; packages build of the modules go.sum names" $(t1) "\"store_mb\": $(mb $S1)"
serve $S1 $P
REG=$("$Z" oci create -endpoint $U | tr -d '\n')
t0; "$Z" oci push -endpoint $U -tree $REG $OCI $W/oci1 lab/gron:v1 >/dev/null; step "oci push and settle, image v1" $(t1)
R="-role src=data -role mods=packages -role cache=gocache -role bin=data,from=src+mods+cache,builder=go1.27.5-trimpath -role image=image,from=bin"
M="src=tree:$SRC mods=tree:$MOD cache=tree:$GC bin=tree:$BIN image=tree:$REG"
t0; "$Z" capture create -endpoint $U -name plain $M >/dev/null; step "capture create, the same members (control)" $(t1)
t0; E=$("$Z" release create -endpoint $U -name gron $R $M | get 'x["series"]'); step "release create (capsule 1)" $(t1)
"$Z" release show -endpoint $U $E@1 | get '[(p["member"], p["role"], p["files"], round(p["bytes"]/1e6, 2)) for p in x["parts"]]'
"$Z" release show -endpoint $U $E@1 | get '[(p["member"], [(m["member"], m["check"]) for m in p["provenance"]["materials"]]) for p in x["parts"] if p.get("provenance")]'
"$Z" release show -endpoint $U $E@1 | get '[(r.get("repository"), r.get("tag"), r["digest"][:19], r.get("platforms")) for p in x["parts"] if p.get("image") for r in p["image"]["refs"]], [(p["image"]["blobs"], p["image"]["stored"], p["image"]["recipes"]) for p in x["parts"] if p.get("image")], [(p["gocache"]["actions"], p["gocache"]["outputs"], p["gocache"].get("unnamed", 0)) for p in x["parts"] if p.get("gocache")]'
stop
step "store after capsule 1" 0 "\"store_mb\": $(mb $S1)"
t0; "$Z" repack -store $S1 -apply >/dev/null; step "repack -apply (settled)" $(t1) "\"store_mb\": $(mb $S1)"

echo "== release 2: one source edit, the cache after the second build, the new program and image"
t0
"$Z" tree sync -store $S1 $W/src2 $SRC >/dev/null
"$Z" tree sync -store $S1 $W/gocache $GC >/dev/null
"$Z" tree sync -store $S1 $W/bin2 $BIN >/dev/null
step "tree sync: sources, cache, program" $(t1)
serve $S1 $P
t0; "$Z" oci push -endpoint $U -tree $REG $OCI $W/oci2 lab/gron:v2 >/dev/null; step "oci push and settle, image v2" $(t1)
t0; "$Z" release take -endpoint $U $E >/dev/null; step "release take (capsule 2)" $(t1)
"$Z" release diff -endpoint $U $E@1 $E@2 | get '[(m["member"], m["status"], m.get("kept"), m.get("added"), m.get("removed"), m.get("changed")) for m in x["members"]]'
echo "== the registry moves on: v1 removed, its tree retained to one generation by oci itself"
"$Z" oci rm -endpoint $U -tree $REG $OCI lab/gron:v1 >/dev/null
"$Z" tree generations -endpoint $U $REG | get 'x' || true
"$Z" tree delete -endpoint $U $REG 2>&1 | cut -c1-140 || true
stop
step "store after capsule 2" 0 "\"store_mb\": $(mb $S1)"
t0; "$Z" repack -store $S1 -apply >/dev/null; step "repack -apply (settled)" $(t1) "\"store_mb\": $(mb $S1)"
sync; echo 3 > /proc/sys/vm/drop_caches 2>/dev/null || true
t0; "$Z" release show -store $S1 -verify $E@1 | get '[(a["member"], a["data"], a["ready"]) for a in x["available"]]'; step "release show -verify capsule 1, cold" $(t1)

echo "== export for consumers without zeros3, and check"
t0; "$Z" release export -store $S1 -layout $L/x2 $E@2 | get 'x["recovered"]'; step "release export -layout capsule 2 (images rebuilt and checked)" $(t1) "\"mb\": $(mb $L/x2)"
t0; "$Z" release check $L/x2 | get 'x["recovered"]'; step "release check of the directory, no store" $(t1)
t0; python3 -I "$(dirname "$0")/relcheck.py" $L/x2; step "independent reader (code/relcheck.py), no zeros3" $(t1)
echo "-- docker load of the exported image, and its digests"
docker rmi -f lab/gron:v1 lab/gron:v2 >/dev/null 2>&1 || true
t0; tar -C $L/x2/image -cf - . | docker load -q; step "docker load of the export (both tags)" $(t1)
for v in v1 v2; do
  want=$(python3 -c "import json,sys; print(json.load(open(sys.argv[1]))['manifests'][0]['digest'])" $W/oci${v#v}/index.json)
  got=$(docker image inspect lab/gron:$v --format '{{.Id}}')
  echo "lab/gron:$v docker id $got, published index digest $want, equal: $([ "$got" = "$want" ] && echo yes || echo no)"
done
echo "-- a build from the exported modules and cache, offline"
B=$L/build && mkdir -p $B && cp -r $W/src2 $B/src
t0; (cd $B/src && GOMODCACHE=$B/mods GOCACHE=$L/x2/cache GOPROXY=file://$L/x2/mods/go GOFLAGS="-modcacherw -trimpath" GOSUMDB=off CGO_ENABLED=0 GOTOOLCHAIN=local go build -o $B/gron . ); step "go build from the exported cache and package set (offline proxy)" $(t1)
echo "the program equals capsule 2's bin/gron: $(cmp -s $B/gron $L/x2/bin/gron && echo yes || echo no)"
cp -r $W/src2 $B/cold
t0; (cd $B/cold && GOMODCACHE=$B/mods2 GOCACHE=$B/empty GOPROXY=file://$L/x2/mods/go GOFLAGS="-modcacherw -trimpath" GOSUMDB=off CGO_ENABLED=0 GOTOOLCHAIN=local go build -o $B/gron-cold . ); step "control: go build with an empty cache (offline proxy)" $(t1)
echo "cold program equal too: $(cmp -s $B/gron-cold $L/x2/bin/gron && echo yes || echo no)"

echo "== the plain way: directories, file-level copies by hard link, sha256sum"
t0; mkdir -p $L/m1 && cp -a $W/src1 $L/m1/src && cp -a $MODS $L/m1/mods && cp -a $W/gocache1 $L/m1/cache && cp -a $W/bin1 $L/m1/bin && cp -a $W/oci1 $L/m1/image && (cd $L/m1 && find . -type f ! -name SUMS -print0 | sort -z | xargs -0 sha256sum > SUMS); step "mirror 1: copies and sha256sum" $(t1) "\"mb\": $(mb $L/m1)"
t0; mkdir -p $L/m2 && rsync -ac --link-dest=$L/m1/src $W/src2/ $L/m2/src/ && rsync -ac --link-dest=$L/m1/mods $MODS/ $L/m2/mods/ && rsync -ac --link-dest=$L/m1/cache $W/gocache/ $L/m2/cache/ && rsync -ac --link-dest=$L/m1/bin $W/bin2/ $L/m2/bin/ && rsync -ac --link-dest=$L/m1/image $W/oci2/ $L/m2/image/ && (cd $L/m2 && find . -type f ! -name SUMS -print0 | sort -z | xargs -0 sha256sum > SUMS); step "mirror 2: rsync -c --link-dest and sha256sum" $(t1) "\"both_mb\": $(du -sbc $L/m1 $L/m2 | tail -1 | awk '{printf "%.2f", $1/1e6}')"
t0; tar -C $L -cf - m1 | gzip -1 > $L/m1.tar.gz; step "mirror 1 as tar.gz -1" $(t1) "\"mb\": $(mb $L/m1.tar.gz)"
t0; tar -C $L -cf - m1 m2 | gzip -1 > $L/m12.tar.gz; step "mirrors 1 and 2 as one tar.gz -1 (links once)" $(t1) "\"mb\": $(mb $L/m12.tar.gz)"
t0; mkdir $L/r2 && cp -r $L/m2/. $L/r2/ && (cd $L/r2 && sha256sum --quiet -c SUMS); step "mirror recovery: copy back and sha256sum -c" $(t1)
echo "the mirror of image v2 holds v1? $(ls $L/m2/image/blobs/sha256 | wc -l) blobs; its index names $(python3 -c "import json,sys; print(len(json.load(open(sys.argv[1]))['manifests']))" $L/m2/image/index.json) image(s)"

echo "== independent recovery: an archive of capsule 1 into an empty store, the registry served from it"
t0; "$Z" release export -store $S1 -out $L/c1.tar $E@1 >/dev/null; step "release export (archive) capsule 1" $(t1) "\"mb\": $(mb $L/c1.tar)"
t0; "$Z" archive import -store $S2 $L/c1.tar >/dev/null; step "archive import into an empty store" $(t1) "\"store_mb\": $(mb $S2)"
serve $S2 $Q
G1=$("$Z" release show -endpoint $V $E@1 | get '[p["generation"] for p in x["parts"] if p["member"]=="image"][0]')
t0; "$Z" release show -endpoint $V $E@1 | get '[(a["member"], a["ready"]) for a in x["available"]]'; step "release show on the second store" $(t1)
t0; "$Z" oci pull -endpoint $V -tree $REG -dir $L/ocic2 lab/gron:v1 $L/pulled1 | tail -c 120; step "oci pull v1 from the restored registry (capsule 1's generation is its head there)" $(t1)
python3 - $W/oci1 $L/pulled1 <<'P'
import json, os, sys
a, b = sys.argv[1], sys.argv[2]
def blobs(d): return {n: open(os.path.join(d, "blobs/sha256", n), "rb").read() for n in os.listdir(os.path.join(d, "blobs/sha256"))}
x, y = blobs(a), blobs(b)
top = json.load(open(os.path.join(b, "index.json")))["manifests"][0]["digest"].split(":")[1]
print("pulled blobs", len(y), "all byte-equal to the published ones:", all(x.get(k) == v for k, v in y.items()), "; top digest", top[:12], "in published:", top in x)
P
stop

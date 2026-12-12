#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2239/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma2239/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2239/src/; done
rm -f ma2239/src/{zeros3.go,zeros3_df23_test.go}
cp "$base"/{zeros3.go,zeros3_df23_test.go} ma2239/src/
python3 ma2193/generate.py ma2239/src/{zeros3.go,zeros3_df23_test.go}
python3 ma2198/generate.py ma2239/src/zeros3.go
test "$(cat ma2209/run.exit)" = 0
python3 ma2209/generate.py ma2239/src/zeros3.go
test "$(cat ma2228/run.exit)" = 0
test "$(cat ma2233/run.exit)" = 0
python3 ma2228/generate.py ma2239/src/zeros3.go
python3 ma2233/generate.py ma2239/src/zeros3.go
test "$(cat ma2236/run.exit)" = 0
python3 ma2236/generate.py ma2239/src/zeros3.go
cp ma2193/ma2193_test.go ma2198/ma2198_test.go ma2209/ma2209_test.go ma2218/ma2218_test.go ma2224/ma2224_test.go ma2228/ma2228_test.go ma2233/ma2233_test.go ma2236/ma2236_test.go ma2239/src/
python3 - ma2239/src/ma2233_test.go <<'ADAPT'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='for _,p:=range idx.entries{'
assert s.count(old)==1
s=s.replace(old,'for i:=range idx.entryCount(){p:=idx.entryAt(i)')
s=s.replace('len(ix.entries)','ix.entryCount()').replace('ix.entries[i]','ix.entryAt(i)')
assert 'ix.entries' not in s and 'idx.entries' not in s
p.write_text(s)
ADAPT
gofmt -w ma2239/src/{zeros3.go,zeros3_df23_test.go,ma2193_test.go,ma2198_test.go,ma2209_test.go,ma2218_test.go,ma2224_test.go,ma2228_test.go,ma2233_test.go,ma2236_test.go}
cp ma2239/src/zeros3.go "$tmp/unstamped.go"
launcher="$(bash ma2110/pinned-producer-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
ln -s "$launcher" "$tmp/producer-launcher"
(cd ma2239/src; ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2239/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma2239/src/zeros3.go) <(normalize "$tmp/unstamped.go")
for name in zeros3.go zeros3_df23_test.go; do
 (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2239/src/$name" || [[ $? == 1 ]])
done >ma2239/df81-remote-source-and-small-upload.patch
cp "$base"/{zeros3.go,zeros3_df23_test.go} "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2239/df81-remote-source-and-small-upload.patch
for name in zeros3.go zeros3_df23_test.go; do cmp "$tmp/$name" "ma2239/src/$name"; done
cd ma2239/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df23_test.go ma2193_test.go ma2198_test.go ma2209_test.go ma2218_test.go ma2224_test.go ma2228_test.go ma2233_test.go ma2236_test.go);$GOMAXPROCS"
serve='B5BlockedRoundTrip|DF23ReadIndexParse|DF23RemoteSpan(Raw|Blocked)|DF23DiskCache(Restart|Eviction)|MA2193SignedRemoteCompactIndexHoldout|MA2198SignedBlockedPrefetchPlanning|MA2209SignedRemoteDiskWriteScratch|MA2233LocalReadIndexBuildExact'
offload='DF22RemoteOffloadReadRecallCollect|DF23ColdManifestsSeparate|DF23RebalanceRecodeOffload|MA2218OffloadApplyByteIdentity|MA2224OffloadResumesInlineAndPagedMultipart|MA2228SparsePersistedMetadataGuard|MA2236BoundedSingletonOffloadExact'
run_phase focus ../raw/focus.log go test -short -v -run "^Test($serve|$offload|DF45ProducerIdentity)$" -count=1 -timeout=170s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" -eq 18
run_phase race_serving ../raw/race-serving.log go test -race -short -v -run "^Test($serve)$" -count=1 -timeout=180s
test "$(grep -c '^--- PASS: Test' ../raw/race-serving.log)" -eq 10
run_phase race_offload ../raw/race-offload.log go test -race -short -v -run "^Test($offload)$" -count=1 -timeout=260s
test "$(grep -c '^--- PASS: Test' ../raw/race-offload.log)" -eq 7
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit

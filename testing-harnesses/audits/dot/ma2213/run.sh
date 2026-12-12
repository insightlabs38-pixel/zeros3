#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2213/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma2213/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2213/src/; done
rm -f ma2213/src/{zeros3.go,zeros3_df23_test.go}
cp "$base"/{zeros3.go,zeros3_df23_test.go} ma2213/src/
python3 ma2193/generate.py ma2213/src/{zeros3.go,zeros3_df23_test.go}
python3 ma2198/generate.py ma2213/src/zeros3.go
test "$(cat ma2209/run.exit)" = 0
python3 ma2209/generate.py ma2213/src/zeros3.go
cp ma2193/ma2193_test.go ma2198/ma2198_test.go ma2209/ma2209_test.go ma2213/src/
gofmt -w ma2213/src/{zeros3.go,zeros3_df23_test.go,ma2193_test.go,ma2198_test.go,ma2209_test.go}
cp ma2213/src/zeros3.go "$tmp/unstamped.go"
launcher="$(bash ma2110/pinned-producer-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
ln -s "$launcher" "$tmp/producer-launcher"
(cd ma2213/src; ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2213/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma2213/src/zeros3.go) <(normalize "$tmp/unstamped.go")
for name in zeros3.go zeros3_df23_test.go; do
 (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2213/src/$name" || [[ $? == 1 ]])
done >ma2213/df81-remote-read-and-scratch.patch
cp "$base"/{zeros3.go,zeros3_df23_test.go} "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2213/df81-remote-read-and-scratch.patch
for name in zeros3.go zeros3_df23_test.go; do cmp "$tmp/$name" "ma2213/src/$name"; done
cd ma2213/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df23_test.go ma2193_test.go ma2198_test.go ma2209_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(B5BlockedRoundTrip|DF23ReadIndexParse|DF23RemoteSpan(Raw|Blocked)|DF23DiskCache(Restart|Eviction)|DF23RebalanceRecodeOffload|DF45ProducerIdentity|MA2193SignedRemoteCompactIndexHoldout|MA2198SignedBlockedPrefetchPlanning|MA2209SignedRemoteDiskWriteScratch)$' -count=1 -timeout=150s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" -eq 11
run_phase race ../raw/race.log go test -race -short -v -run '^Test(B5BlockedRoundTrip|DF23ReadIndexParse|DF23RemoteSpan(Raw|Blocked)|DF23DiskCache(Restart|Eviction)|DF23RebalanceRecodeOffload|MA2193SignedRemoteCompactIndexHoldout|MA2198SignedBlockedPrefetchPlanning|MA2209SignedRemoteDiskWriteScratch)$' -count=1 -timeout=190s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" -eq 10
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit

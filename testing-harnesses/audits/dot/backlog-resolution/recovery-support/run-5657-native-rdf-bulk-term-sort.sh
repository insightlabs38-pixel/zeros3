#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5657/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_RDF5657_SOURCE=/tmp/zs-rdf5651/sample.nq
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner267/zeros3.go ]];then mkdir -p owner267;curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/cd62e7e792a79ee058d6b00142d87c5ba508c3fa/zeros3.go -o owner267/zeros3.go;fi
test "$(git hash-object owner267/zeros3.go)" = 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722
printf 'cfab7ef914e208323a4cd56882931d2ed6ab5d5b791541dadcc6187ce18adfed  owner267/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-rdf5603 /tmp/zs-rdf5651
 if ! test -f /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz;then curl -fLsS --retry 2 --max-time 120 https://en-word.net/static/english-wordnet-2026.ttl.gz -o /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz;fi
 PYTHONPATH=/tmp/zs-rdf5602/lib python -c 'import pyoxigraph;assert pyoxigraph.__version__=="0.5.14"' || exit 75
 PYTHONPATH=/tmp/zs-rdf5602/lib python studies/5651/produce.py /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz "$ZS_RDF5657_SOURCE" > "$out/producer-replay.txt"
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/rdf5657.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner267/zeros3.go "$build/zeros3.go";cp studies/5657/{actual_test.go,controls_test.go} "$build/"
# Actual original binary: same input test without production-specific controls.
set +e;(cd "$build";go test -c -o "$r/large-temp/5657-stock-$$" zeros3.go actual_test.go) > "$out/stock-build.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/stock-build.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
stock="$r/large-temp/5657-stock-$$";trap 'rm -rf -- "$build";rm -f -- "$stock"' EXIT
patch --batch --fuzz=0 -p1 -d "$build" < studies/5657/candidate.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = b72fc620ab31efd63225eccd469ecb753b5f9c43
printf '9a7005d3bc4a62da2377b847c0b16503617df198e8dcf0d8468770befd264ec5  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt"
echo 0 > "$out/replay.exit"
set +e;(cd "$build";go test -c -o "$build/candidate" zeros3.go actual_test.go controls_test.go) > "$out/build.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/build.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
set +e;python studies/5657/run_arms.py "$out" "$stock" "$build/candidate" > "$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/actual.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
set +e;"$build/candidate" -test.v -test.run '^TestRDFBulk(Controls|Cancellation)5657$' -test.timeout 20m > "$out/controls.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/controls.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
# Focused race on all control branches, not a blanket suite.
set +e;(cd "$build";go test -race -v -run '^TestRDFBulk(Controls|Cancellation)5657$' -timeout 20m zeros3.go actual_test.go controls_test.go) > "$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/race.exit";echo "$rc" > "$out/native-reference.exit";exit "$rc"

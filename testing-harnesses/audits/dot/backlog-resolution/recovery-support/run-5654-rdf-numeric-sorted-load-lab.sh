#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5654/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_RDF5651_SOURCE=/tmp/zs-rdf5651/sample.nq
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
src=/tmp/zs-df267-review/zeros3.go
if [[ ! -f "$src" ]];then mkdir -p "$(dirname "$src")";curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/cac6fc1424c16b3b4d75d2fcdbbd9c0bb7c5c643/zeros3.go -o "$src";fi
test "$(git hash-object "$src")" = 86443a3554108875f8b00ff2bc6dde3b57359b1b
printf 'e269f766b6bbcb362d64787529c699b9d8549be6d87f11454c1cf01febe0a5cb  %s\n' "$src"|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-rdf5603 /tmp/zs-rdf5651
 if ! test -f /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz;then curl -fLsS --retry 2 --max-time 120 https://en-word.net/static/english-wordnet-2026.ttl.gz -o /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz;fi
 printf '27c26bc9cb3f408e5791909e3a4fd308d78e5c33693fe484a4110e5c9e74a159  /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz\n'|sha256sum -c -
 PYTHONPATH=/tmp/zs-rdf5602/lib python -c 'import pyoxigraph;assert pyoxigraph.__version__=="0.5.14"' || { echo 'Exact producer PyOxigraph 0.5.14 not available';exit 75; }
 PYTHONPATH=/tmp/zs-rdf5602/lib python studies/5651/produce.py /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz "$ZS_RDF5651_SOURCE" > "$out/producer-replay.txt"
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/rdf5654.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp "$src" "$build/zeros3.go";cp studies/5654/reference_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5654/lab.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = fd2b5047f5e238f50c6dc36be7b99037018e2932
printf '6783da5ee7e0e82704c7cb1f48d569fa61b37c6e50adedb501c815a3ca236a68  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt"
echo 0 > "$out/replay.exit"
export ZS_RDF5651_SORTER="$build/sorter"
go build -o "$ZS_RDF5651_SORTER" studies/5651/sorter.go > "$out/sorter-build.txt" 2>&1
set +e;(cd "$build";go test -v -run '^TestRDFNumericSortedLoad5654$' -timeout=20m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr803/run.exit || exit 0
(cd lr803/fixture; sha256sum -c ../raw/archives.sha256)
(cd lr737/fixture; sha256sum -c ../raw/archives.sha256)
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr803/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" LR803_ROOT="$r"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr803/src/;done
cp "$source" lr803/src/zeros3.go
gofmt -w lr803/pack_costs_test.go
cp lr803/pack_costs_test.go lr803/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr803/src/{zeros3.go,pack_costs_test.go} lr737/raw/archives.sha256 lr803/raw/archives.sha256);$GOMAXPROCS"
cd lr803/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR803NativePackRecordCosts$' -count=1 -timeout=250s
cd "$r"
for ix in {0..5}; do
  cmp "lr803/tmp/curl-$ix-false-logical.refs" "lr737/tmp/curl-$((19+ix))-plain.refs"
  cmp "lr803/tmp/curl-$ix-true-logical.refs" "lr737/tmp/curl-$((19+ix))-gzip.refs"
done
sha256sum lr803/tmp/*refs >lr803/raw/references.sha256
fixed="$(sed -n 's/.*physical representative .* fixed=\([0-9][0-9]*\)$/\1/p' lr803/raw/focus.log)"
[[ "$fixed" =~ ^[0-9]+$ ]]
for family in curl libarchive; do
  for mode in true false tree; do
    python3 lr802/placement.py --pack-overhead "$fixed" --labels "$family-$mode-stored" lr803/tmp/"$family"-{0,1,2,3,4,5}-"$mode"-stored.refs >lr803/raw/"$family"-"$mode"-stored.csv
  done
done
python3 lr803/summarize.py lr803/raw/*.csv >lr803/raw/summary.json
sha256sum lr803/raw/*.csv lr803/raw/summary.json >lr803/raw/placements.sha256
printf '0\n' >lr803/run.exit

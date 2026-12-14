#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3206/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3203/run.exit)" = 0
test "$(git hash-object ma3203/src/zeros3.go)" = "$(cat ma3203/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3206/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=1800MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3206/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3206/src/$n";done
ln -sfn "$r/ma3186/src/zeros3_fb02_fuzz_test.go" ma3206/src/
test ! -L ma3206/src/zeros3.go
cp ma3203/src/zeros3.go ma3206/src/zeros3.go
cp ma3206/native_test.go ma3206/src/audit_anchor_fuzz_test.go
cd ma3206/src
gofmt -w audit_anchor_fuzz_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_anchor_fuzz_test.go zeros3_fb02_fuzz_test.go);$GOMAXPROCS"
run_phase packed ../raw/packed.log go test -run '^$' -fuzz '^FuzzMA3206AnchoredSnapshots$' -fuzztime=20s -parallel=1 -timeout=280s
run_phase original ../raw/original.log go test -run '^$' -fuzz '^FuzzFB02SnapshotIndex$' -fuzztime=16s -parallel=1 -timeout=280s
for p in packed original;do grep -q '^PASS$' "../raw/$p.log";done
printf '0\n' >../run.exit

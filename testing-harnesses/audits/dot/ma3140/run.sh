#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3140/run.exit || exit 0
test "$(cat ma3125/run.exit)" = 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3140/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3140/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3140/src/$n";done
test ! -L ma3140/src/zeros3.go
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 ma3125/generate.py ma3121/upstream/zeros3.go ma3140/src/zeros3.go
cp ma3140/optimizer_test.go ma3140/src/audit_optimizer_test.go
cd ma3140/src
gofmt -w zeros3.go audit_optimizer_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_optimizer_test.go);$GOMAXPROCS"
targets="^TestMA3140OptimizeBetweenSignedReads$"
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=600s
for p in focus;do grep -q 'MA3140 exact signed foreground ranges=576' "../raw/$p.log";done
printf '0\n' >../run.exit

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr891/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3278/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr891/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
test "$(git hash-object ma3268/src/zeros3.go)" = "$(cat ma3268/raw/engine.blob)"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go}; do ln -sfn "$f" lr891/src/; done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go; do ln -sfn "$r/ma3121/upstream/$n" "lr891/src/$n"; done
test ! -L lr891/src/zeros3.go
python3 ma3278/generate.py ma3268/src/zeros3.go lr891/src/zeros3.go
cp lr891/lr891_test.go lr891/src/audit_multipart_reference_test.go
cd lr891/src
gofmt -w zeros3.go audit_multipart_reference_test.go
cmp zeros3.go "$r/ma3278/src/zeros3.go"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_multipart_reference_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR891(SignedMultipartModel|PinnedPartsDuringSignedWrites)$' -count=1 -timeout=140s
run_phase race ../raw/race.log go test -short -race -v -run '^TestLR891(SignedMultipartModel|PinnedPartsDuringSignedWrites)$' -count=1 -timeout=165s
for p in focus race; do test "$(grep -c 'LR891 exact steps=120' "../raw/$p.log")" = 6; test "$(grep -c 'LR891 exact concurrent cut' "../raw/$p.log")" = 2; done
printf '0\n' >../run.exit

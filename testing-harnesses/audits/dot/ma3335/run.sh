#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3335/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p ma3335/{src,tmp,raw}
python3 ma3335/hydrate.py | tee ma3335/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3335/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3335/src/;done
python3 ma3335/generate.py ma3335/upstream/zeros3.go ma3335/src/zeros3.go
cp ma3335/ma3335_test.go ma3335/src/audit_loose_due_test.go
cd ma3335/src
gofmt -w zeros3.go audit_loose_due_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../owner-root.json zeros3.go audit_loose_due_test.go);$GOMAXPROCS"
targets='^(TestMA3335MaturePrefixWake|TestDF101LooseChunksPacked)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log go test -short -race -v -run "$targets" -count=1 -timeout=280s
for p in focus race;do test "$(grep -c 'MA3335 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit

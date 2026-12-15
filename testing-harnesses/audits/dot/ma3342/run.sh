#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3342/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p ma3342/{src,tmp,raw}
test "$(cat ma3337/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3342/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3342/src/;done
cp ma3335/upstream/zeros3.go ma3342/src/zeros3.go
patch --batch --fuzz=0 --quiet ma3342/src/zeros3.go <ma3337/sealed-df103-loose-prefix-idle-deadline.patch
test "$(git hash-object ma3342/src/zeros3.go)" = "$(cat ma3337/raw/engine.blob)"
cp ma3342/ma3342_test.go ma3342/src/audit_dual_deadline_test.go
cd ma3342/src
gofmt -w zeros3.go audit_dual_deadline_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3335/owner-root.json zeros3.go audit_dual_deadline_test.go);$GOMAXPROCS"
targets='^(TestMA3342BothQuietDeadlines|TestDF27SweepRemoteStaging)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log go test -short -race -v -run "$targets" -count=1 -timeout=280s
for p in focus race;do test "$(grep -c 'MA3342 exact' "../raw/$p.log")" = 2;done
printf '0\n' >../run.exit

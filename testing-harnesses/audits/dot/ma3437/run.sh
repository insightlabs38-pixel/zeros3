#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3437/run.exit || exit 0
test "$(cat ma3433/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
mkdir -p ma3437/{raw,src,tmp}
test "$(git hash-object ma3382/upstream/zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
wants="$(cat ma3433/raw/engine.blob)"
[[ "$wants" =~ ^[0-9a-f]{40}$ ]]
cp ma3382/upstream/zeros3.go ma3437/src/zeros3.go
patch --batch --fuzz=0 --quiet ma3437/src/zeros3.go <ma3433/sealed-df104-105-owner-redo-contiguous-preflight.patch
test "$(git hash-object ma3437/src/zeros3.go)" = "$wants"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3437/src/;done
cp ma3433/ma3433_test.go ma3437/src/audit_clean_current_test.go
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3437/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=78 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cd ma3437/src
gofmt -w audit_clean_current_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_clean_current_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestDF105KillDuringImports$' -count=1 -timeout=300s
run_phase race ../raw/race.log go test -short -race -v -run '^TestDF105KillDuringImports$' -count=1 -timeout=420s
for lane in focus race;do
 test "$(grep -c '^    --- PASS: TestDF105KillDuringImports/' "../raw/$lane.log")" = 11
 grep -q '^--- PASS: TestDF105KillDuringImports' "../raw/$lane.log"
done
printf 'MA3437 exact: 11 real process cuts normal and race, stamped engine %s\n' "$wants" >../raw/summary.log
printf '0\n' >../run.exit

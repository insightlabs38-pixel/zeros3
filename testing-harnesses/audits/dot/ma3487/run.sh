#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3486/run.exit)" = 0
test ! -f ma3487/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
mkdir -p ma3487/{src,tmp,raw}
test "$(git hash-object ma3382/upstream/zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
want="$(cat ma3486/raw/engine.blob)"
[[ "$want" =~ ^[0-9a-f]{40}$ ]]
cp ma3382/upstream/zeros3.go ma3487/src/zeros3.go
patch --batch --fuzz=0 --quiet ma3487/src/zeros3.go <ma3486/sealed-df104-105-native-signed-wire-and-decoded-scratch.patch
test "$(git hash-object ma3487/src/zeros3.go)" = "$want"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3487/src/;done
cp ma3486/ma3486_test.go ma3487/src/audit_clean_current_test.go
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3487/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
cd ma3487/src
gofmt -w audit_clean_current_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_clean_current_test.go);$GOMAXPROCS"
testcase='^TestMA3486VerifiedCompressedPrefix$'
run_phase focus ../raw/focus.log go test -short -v -run "$testcase" -count=1 -timeout=220s
run_phase race ../raw/race.log go test -short -race -v -run "$testcase" -count=1 -timeout=280s
for p in focus race;do grep -q 'MA3486 exact: protected verified compressed prefix' "../raw/$p.log";done
printf '%s\n' "$want" >../raw/engine.blob
printf '0\n' >../run.exit

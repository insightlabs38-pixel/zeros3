#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma3984/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4164/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4164/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4164/src/;done
test "$(cat ma4110/run.exit)" = 0
test "$(cat ma4140/run.exit)" = 0
test "$(cat ma4144/run.exit)" = 0
test "$(cat ma4146/run.exit)" = 0
python3 ma4144/make-fixtures.py
export MA4164_ROOT="$PWD/ma4144"
python3 ma4140/generate.py ma3984/upstream/zeros3.go ma4164/tmp/factors.go
python3 ma4146/generate.py ma4164/tmp/factors.go ma4164/tmp/heads.go
python3 ma4164/generate.py ma4164/tmp/heads.go ma4164/src/zeros3.go
cp ma4164/ma4164_test.go ma4164/src/audit_history_prune_typed_test.go
cd ma4164/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go ../../ma4144/fixture.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^TestMA4164CompleteFrameReserve$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4164 exact' "../raw/$p.log")" = 10;done
printf '0\n' >../run.exit

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
if [[ ! -f ma3782/run.exit ]];then bash ma3782/run.sh;fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3782/upstream/zeros3.go)" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
test "$(cat ma3782/run.exit)" = 0
test ! -f lr958/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p lr958/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3782/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr958/src/;done
cp ma3782/upstream/zeros3.go lr958/src/zeros3.go
cp lr956/lr956_test.go lr958/src/audit_history_prune_typed_test.go
cd lr958/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3782/owner-root.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^(TestLR956NativeProjectionCosts)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env LR956_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do n=3; [[ "$p" != race ]] || n=2; test "$(grep -c 'LR956 exact' "../raw/$p.log")" = "$n";done
for name in focus.log race.log.race.attempt.Q1l0O4;do test "$(grep -c '^--- PASS: TestFB16' "../../lr956/raw/$name")" = 2;done
printf '0\n' >../../lr956/run.exit
printf '0\n' >../run.exit

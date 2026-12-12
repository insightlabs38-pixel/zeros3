#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2442/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2442/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-ead4660"
if [ ! -s "$base/zeros3_df87_test.go" ]; then
 python3 run-tools/restore-pinned-root.py ma2442/root-manifest.json "$base"
fi
test "$(git hash-object "$base/zeros3.go")" = 7b5e55be478bd496d8ccc290d75e1e693a013a18
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2442/src/; done
rm -f ma2442/src/zeros3.go
cp "$base/zeros3.go" ma2442/src/
python3 ma2442/generate.py ma2442/src/zeros3.go
gofmt -w ma2442/src/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2442/src/zeros3.go || [[ $? == 1 ]]) >ma2442/df87-preview-compact-verify-jobs.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2442/df87-preview-compact-verify-jobs.patch
cmp "$tmp/zeros3.go" ma2442/src/zeros3.go
cd ma2442/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestDF87(WholePlanCoversEveryReference|WholeLogicalDamageEqualsIncumbent|WholeDamageAfterScanEqualsIncumbent|BodiesEqualIncumbent)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^TestDF87(WholeDamageAfterScanEqualsIncumbent|BodiesEqualIncumbent)$' -count=1 -timeout=180s
printf '0\n' >../run.exit

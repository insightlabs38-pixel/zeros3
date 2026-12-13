#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2643/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2643/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2642/run.exit)" = 0
for name in baseline src report; do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2643/$name/";done
 cp ma2601/original/zeros3_df88_test.go "ma2643/$name/"
 if [[ "$name" != baseline || ! -s ma2643/raw/baseline.log.before.sha256 || ! -s ma2643/baseline/ma2643_test.go ]]; then
  cp ma2643/ma2643_test.go "ma2643/$name/"
 fi
 gofmt -w "ma2643/$name/ma2643_test.go"
done
cp ma2601/original/zeros3.go ma2643/baseline/
python3 ma2643/patch.py ma2601/original/zeros3.go ma2643/src/zeros3.go
python3 ma2643/patch.py ma2601/original/zeros3.go ma2643/report/zeros3.go report-only
gofmt -w ma2643/src/zeros3.go ma2643/report/zeros3.go
git hash-object ma2643/report/zeros3.go >ma2643/raw/report-engine.blob
git hash-object ma2643/src/zeros3.go >ma2643/raw/engine.blob
launch_baseline() {
 local rc=0
 go test -short -v -run '^TestMA2643DirectoryFallbackReporting$' -count=2 -timeout=205s || rc=$?
 printf 'MA2643 test_exit=%d\n' "$rc"
}
bind() { export AUDIT_INPUT_KEY="$(go version);$(sha256sum {zeros3,zeros3_df88_test,ma2643_test}.go);$GOMAXPROCS"; }
(cd ma2643/baseline;bind;run_phase before ../raw/baseline.log launch_baseline;test "$(grep -c 'MA2643 report=' ../raw/baseline.log)" = 6)
cd ma2643/src
bind
tests='^(TestMA2643DirectoryFallbackReporting|TestMA2643NativeRequiredCLI|TestDF86DirSyncWindowsMatchPerFile)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=205s
cd ../report
bind
run_phase report ../raw/report.log go test -short -v -run '^TestMA2643DirectoryFallbackReporting$' -count=1 -timeout=205s
printf '0\n' >../run.exit

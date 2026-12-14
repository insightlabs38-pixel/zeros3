#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3142/run.exit || exit 0
test "$(cat ma3119/run.exit)" = 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3142/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3142/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3142/src/$n";done
test ! -L ma3142/src/zeros3.go
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
export MA3142_FIXTURES="$r/lr737/fixture"
(cd lr737/fixture;sha256sum -c ../raw/archives.sha256)
python3 ma3113/generate.py ma3121/upstream/zeros3.go ma3142/tmp/ordered.go
python3 ma3119/generate.py ma3142/tmp/ordered.go ma3142/src/zeros3.go
cp ma3120/history_pages_test.go ma3142/src/audit_archive_pages_test.go
cp ma3142/release_test.go ma3142/src/audit_release_test.go
cp ma3142/readback_test.go ma3142/src/audit_release_readback_test.go
cd ma3142/src
gofmt -w zeros3.go audit_release_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_release_test.go audit_release_readback_test.go);$GOMAXPROCS"
targets='^TestMA3142ReleasePrune$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=360s
grep -q 'MA3142 exact real release plans=192' ../raw/focus.log
printf '0\n' >../run.exit

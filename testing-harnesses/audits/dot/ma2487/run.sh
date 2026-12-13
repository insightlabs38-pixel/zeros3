#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2487/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2487/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
if [ ! -s ma2478/tmp/exact-preview.go ];then bash ma2478/run.sh;fi
test "$(git hash-object ma2478/tmp/exact-preview.go)" = bd00a1b7e54c63f347d2d1427cdc979eb1b2876b
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2487/src/; done
rm -f ma2487/src/zeros3.go
cp ma2478/tmp/exact-preview.go ma2487/src/zeros3.go
cp ma2487/ma2487_test.go ma2487/src/
python3 ma2487/generate.py ma2487/src/zeros3.go
gofmt -w ma2487/src/{zeros3,ma2487_test}.go
cd ma2487/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go ma2487_test.go);$GOMAXPROCS"
export LR631_CORPUS="$PWD/../../lr621/corpus"
(cd "$LR631_CORPUS"; sha256sum -c checks-2328.sha256)
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$LR631_CORPUS/checks-2328.sha256")"
run_phase focus ../raw/native.log go test -short -v -run '^TestMA2487(FullVerifyIdenticalProofShares|NegativeReportControl)$' -count=1 -timeout=215s
test "$(grep -c 'MA2487 row' ../raw/native.log)" = 54
printf '0\n' >../run.exit

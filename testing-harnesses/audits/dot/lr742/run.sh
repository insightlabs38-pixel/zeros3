#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr742/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/lr742/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
if [ ! -s "$base/zeros3_df87_test.go" ]; then
 python3 run-tools/restore-pinned-root.py ma2452/root-manifest.json "$base"
fi
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" lr742/src/; done
rm -f lr742/src/zeros3.go
cp "$base/zeros3.go" lr742/src/
cp lr742/lr742_test.go lr742/src/
python3 lr741/generate.py lr742/src/zeros3.go
gofmt -w lr742/src/{zeros3,lr742_test}.go
cd lr742/src
export LR740_ROOT="$PWD/../../lr740/tmp"
(cd ../..; sha256sum -c lr740/raw/inputs.sha256)
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../../lr740/raw/inputs.sha256)"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go lr742_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestLR742JointProofBudget$' -count=1 -timeout=185s
test "$(grep -c 'LR742 row' ../raw/native.log)" = 30
grep -q '^--- PASS: TestLR742JointProofBudget' ../raw/native.log
printf '0\n' >../run.exit

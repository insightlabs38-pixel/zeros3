#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2475/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2475/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
if [ ! -s "$base/zeros3_df87_test.go" ]; then
 python3 run-tools/restore-pinned-root.py ma2452/root-manifest.json "$base"
fi
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2475/src/; done
rm -f ma2475/src/zeros3.go
cp "$base/zeros3.go" ma2475/src/
cp ma2475/ma2475_test.go ma2475/src/
python3 ma2467/generate.py ma2475/src/zeros3.go
python3 ma2467/phases.py ma2475/src/zeros3.go
cp "$base/zeros3.go" ma2475/tmp/zeros3.go
python3 ma2475/clean.py ma2475/tmp/zeros3.go
gofmt -w ma2475/src/{zeros3,ma2475_test}.go ma2475/tmp/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2475/tmp/zeros3.go || [[ $? == 1 ]]) >ma2475/df87-preview-seeded-window-boundaries.patch
(cd ma2475/tmp; git hash-object zeros3.go; sha256sum zeros3.go) >ma2475/raw/candidate.hashes
cd ma2475/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
(cd "$LR631_CORPUS"; sha256sum -c checks-2328.sha256)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2475_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2475(FullRemoteVerify|ScanPartition)$' -count=1 -timeout=185s
test "$(grep -c 'MA2475 row' ../raw/native.log)" = 36
grep -q '^--- PASS: TestMA2475FullRemoteVerify' ../raw/native.log
printf '0\n' >../run.exit

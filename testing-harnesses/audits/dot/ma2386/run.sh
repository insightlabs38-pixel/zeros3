#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2386/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2386/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2386/src/; done
rm -f ma2386/src/zeros3.go
cp "$base/zeros3.go" ma2386/src/
python3 ma2386/generate.py ma2386/src/zeros3.go
cp ma2386/ma2386_test.go ma2386/src/
gofmt -w ma2386/src/ma2386_test.go
cd ma2386/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2386_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2386QuietPackSelection$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA2386QuietPackSelection' ../raw/native.log
printf '0\n' >../run.exit

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..180};do
  [[ ! -f ma2717/run.exit ]] || break
  if grep -Eq 'phase .* exited [1-9]|FAILED' ma2717/driver.log;then exit 1;fi
  sleep 10
done
test "$(cat ma2717/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2722/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2722/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cd ma2717/src
test "$(git hash-object zeros3.go)" = "$(cat ../raw/engine.blob)"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df{22_remote,23,55_remote,87,88}_test.go);$GOMAXPROCS"
tests='^TestDF55DeepVerify(IndependentOfRemoteCache|PayloadIndependentOfRemoteCache|PayloadColdControl|SeedsDiskCache|WarmMemoryCache)$'
out="$r/ma2722/raw"
run_phase focus "$out/focus.log" go test -short -v -run "$tests" -count=1 -timeout=280s
tests='^TestDF55DeepVerify(SeedsDiskCache|WarmMemoryCache)$'
run_phase race "$out/race.log" go test -race -short -v -run "$tests" -count=1 -timeout=280s
printf '0\n' >"$r/ma2722/run.exit"

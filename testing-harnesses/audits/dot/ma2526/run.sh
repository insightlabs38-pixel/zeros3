#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2526/run.exit ]||exit 0
test "$(cat ma2522/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2526/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2526_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(git hash-object ma2522/src/zeros3.go)" = b9a89880123e8d6289be55a0431a5e74e089bc93
sha256sum -c ma2526/fixtures.sha256
for variant in baseline candidate;do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2526/$variant/";done
 cp ma2526/ma2526_test.go "ma2526/$variant/"
done
cp "$base/zeros3.go" ma2526/baseline/
cp ma2522/src/zeros3.go ma2526/candidate/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2526/{baseline,candidate}/zeros3.go ma2526/ma2526_test.go ma2526/fixtures.sha256 ma2502/integration-root-manifest.json)"
root="$PWD/ma2526"
for variant in baseline candidate;do
 exe="$root/tmp/$variant.test"
 [ -x "$exe" ]||rm -f "$root/raw/$variant-build.log.$variant-build.sha256"
 (cd "$root/$variant";run_phase "$variant-build" "$root/raw/$variant-build.log" go test -c -o "$exe")
 test -x "$exe"
done
for arm in A0 B A1;do
 exe="$root/tmp/baseline.test"; [[ "$arm" != B ]] || exe="$root/tmp/candidate.test"
 run_phase "$arm" "$root/raw/$arm.log" "$exe" -test.short -test.v -test.run '^TestMA2526DescribeLinkDomains$' -test.count=1 -test.timeout=100s
 test "$(grep -c 'MA2526 lane=' "$root/raw/$arm.log")" = 24
done
printf '0\n' >ma2526/run.exit

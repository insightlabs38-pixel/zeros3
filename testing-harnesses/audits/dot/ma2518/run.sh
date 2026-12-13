#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
[ "$(cat ma2516/run.exit 2>/dev/null||true)" = 0 ] || { echo "requires validated MA2516";exit 2; }
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2518/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2518/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
pristine="$PWD/ma2508/tmp/base"
test "$(git hash-object "$pristine/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(git hash-object ma2516/src/zeros3.go)" = "$(cat ma2516/raw/engine.blob)"
for lane in legacy client;do
 for f in "$pristine"/{go.mod,*_test.go};do ln -sf "$f" "ma2518/$lane/";done
 cp ma2518/ma2518_test.go "ma2518/$lane/"
done
cp "$pristine/zeros3.go" ma2518/legacy/
cp ma2516/src/zeros3.go ma2518/client/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2518/{legacy,client}/zeros3.go ma2518/ma2518_test.go ma2502/integration-root-manifest.json)"
export MA2518_PEER_BINARY="$PWD/ma2518/tmp/legacy.test"
[ -x "$MA2518_PEER_BINARY" ]||rm -f ma2518/raw/legacy.log.legacy.sha256
(cd ma2518/legacy;run_phase legacy ../raw/legacy.log go test -c -o "$MA2518_PEER_BINARY")
(cd ma2518/client;run_phase compat ../raw/compat.log go test -short -v -run '^TestMA2518LegacyPeerProcess$' -count=1 -timeout=50s)
grep -q 'MA2518 legacy-control projected-requests=1 full-items=24 commits=1' ma2518/raw/compat.log
sha256sum "$MA2518_PEER_BINARY" >ma2518/raw/legacy-binary.sha256
printf '0\n' >ma2518/run.exit

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object recovery-df6970/src/zeros3.go)" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test -s ma1153/sst-projected-metadata-df6970.patch
for n in base trial;do cp recovery-df6970/src/{go.mod,*.go} ma1156/$n/;done
cp ma1153/src/zeros3.go ma1156/trial/
sha256sum ma1156/{base,trial}/zeros3.go >ma1156/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1156/tmp"
for mode in base trial;do
 f="$PWD/ma1156/raw/$mode.log"
 set +e
 (cd ma1156/$mode;go test -short -v -run '^TestDF70PrefetchCachedPieces$' -count=16 -timeout=180s) >"$f" 2>&1
 ec=$?
 set -e
 printf '%s\n' "$ec" >"ma1156/raw/$mode.exit"
 printf '%s ' "$mode"
 grep -Ec '^--- (PASS|FAIL): TestDF70PrefetchCachedPieces' "$f" || :
done

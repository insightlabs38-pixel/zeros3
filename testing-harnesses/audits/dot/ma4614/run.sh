#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df119120/upstream/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4614/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .33 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4614/{stock,candidate,raw}
export MA4614_FS="$root/ma4614"
findmnt -no FSTYPE -T "$MA4614_FS" >ma4614/raw/storage-fstype.txt
grep -qx ext4 ma4614/raw/storage-fstype.txt
cp "$base" ma4614/stock/zeros3.go
cp ma4614/check.go ma4614/stock/check_test.go
cd ma4614/stock
gofmt -w check_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go check_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4614Ext4RepairManifestGeometry$' zeros3.go check_test.go
done
printf '0\n' >../run.exit

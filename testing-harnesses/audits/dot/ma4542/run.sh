#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4542/run.exit || exit 0
test "$(cat ma4540/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4542/{raw,src}
python3 ma4540/generate.py "$base" ma4542/src/zeros3.go probe
python3 ma4542/prepare.py ma4538/check.go ma4542/src/shape_test.go
cd ma4542/src;gofmt -w zeros3.go shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run '^TestMA4542NativeRecordConsumers$' -v zeros3.go shape_test.go
done
printf '0\n' >../run.exit

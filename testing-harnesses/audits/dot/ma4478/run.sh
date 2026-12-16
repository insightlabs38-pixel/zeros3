#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4478/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4478_FIXTURES="$root/ma4478/fixtures"
mkdir -p ma4478/{src,raw}
(cd ma4478;sha256sum -c raw/wheel.sha256)
PYTHONPATH="$root/ma4478/vendor" python3 ma4478/materialize.py "$MA4478_FIXTURES" >ma4478/raw/materialize.log
cp owner-df117118/upstream/zeros3.go ma4478/src/zeros3.go
cp ma4478/check.go ma4478/src/shape_test.go
cd ma4478/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go);$(cat ../raw/materialize.log)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run '^TestMA4478SSTTailRead$' -v zeros3.go shape_test.go
 grep -q 'MA4478 case=wide-flat native=true' "../raw/$p.log"
done
printf '0\n' >../run.exit

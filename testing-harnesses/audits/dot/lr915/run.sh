#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr915/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat lr914/run.exit)" = 0
test "$(git hash-object ma3335/upstream/zeros3.go)" = cb73ae26516bdb211defa9fbf6a6aaee7f7b907b
mkdir -p lr915/{raw,tmp,stock,direct,testtmp} lr912/{stock,direct}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .40
work="$(mktemp -d /tmp/zeros3-split-cpu.XXXXXX)";trap 'rm -rf -- "$work"' EXIT
export GOTMPDIR="$work" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2800MiB TMPDIR="$r/lr915/testtmp" LR907_IMG="$r/lr912/inputs"
python3 lr904/verify.py
bash ma3349/fetch.sh
python3 lr912/inputs.py
python3 lr912/stage.go.py
gofmt -w lr912/direct/audit_rotated_gate_test.go
python3 lr915/stage.go.py
for variant in stock direct;do
 for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "lr915/$variant/";done
 python3 lr915/generate.py ma3335/upstream/zeros3.go "lr915/$variant/zeros3.go" "$variant"
 (
  cd "lr915/$variant";gofmt -w zeros3.go audit_thread_gate_test.go
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_thread_gate_test.go ../run.sh);$GOMAXPROCS"
  if [[ ! -x ../tmp/test-$variant ]];then rm -f "../raw/build-$variant.log.build-$variant.sha256";fi
  run_phase "build-$variant" "../raw/build-$variant.log" go test -c -o "../tmp/test-$variant"
 )
done
export AUDIT_INPUT_KEY="$(sha256sum lr915/tmp/test-* lr912/raw/input.json lr915/run.sh);$GOMAXPROCS;$GOGC"
for pair in 0 1 2 3;do
    arms="stock direct";if (( pair%2 ));then arms="direct stock";fi
    for variant in $arms;do
        mode=0;if [[ "$variant" == direct ]];then mode=1;fi
        label="$pair-$variant"
        run_phase "$label" "lr915/raw/$label.log" env LR912_DIRECT="$mode" "lr915/tmp/test-$variant" -test.short -test.v -test.run '^TestLR915ThreadCDC$' -test.count=1 -test.timeout=140s
        test "$(grep -c 'LR915 exact' "lr915/raw/$label.log")" = 4
        test "$(grep -c 'LR915 splitter' "lr915/raw/$label.log")" = 4
    done
done
(
 cd lr915/direct
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_thread_gate_test.go ../../lr912/raw/input.json);$GOMAXPROCS"
 run_phase race ../raw/race.log env LR912_DIRECT=1 go test -short -race -v -run '^TestLR915ThreadCDC$/^squashfs[.]raw$' -count=1 -timeout=160s
 test "$(grep -c 'LR915 exact' ../raw/race.log)" = 1
)
printf '0\n' >lr915/run.exit

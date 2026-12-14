#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for s in ma3276 ma3279;do test "$(cat "$s/run.exit")" = 0;done
if [[ ! -s ma3279/tmp/fixture/cases.json ]];then bash ma3279/run.sh --materials;fi
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3291/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3276/src/zeros3.go)" = ae12846e5494a1382cbd49d548195a3aa726a80b
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1700000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3291/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3291/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3291/src/$n";done
test ! -L ma3291/src/zeros3.go
python3 ma3291/generate.py ma3276/src/zeros3.go ma3291/src/zeros3.go
python3 ma3291/build-test.py ma3279/ma3279_test.go ma3291/src/audit_proof_measurement_test.go
cp ma3259/upstream/zeros3_df97_test.go ma3291/src/
cp ma3276/ma3276_test.go ma3291/src/audit_proof_diagnoses_test.go
cp ma3291/ma3291_test.go ma3291/src/audit_simple_pin_test.go
cd ma3291/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3291ExactDiagnostics$' -count=1 -timeout=220s
run_phase race ../raw/race.log go test -short -race -v -run '^TestMA3291ExactDiagnostics$' -count=1 -timeout=250s
for p in focus race;do test "$(grep -c 'MA3276 exact flat' "../raw/$p.log")" = 3;done
test -x ../tmp/pairs.test || rm -f ../raw/build.log.build.sha256
run_phase build ../raw/build.log go test -c -o ../tmp/pairs.test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$r/ma3279/tmp/fixture/cases.json")"
for i in 0 1 2;do
 seq="0 1 2"; case "$i" in 1)seq="1 2 0";;2)seq="2 0 1";;esac
 for arm in $seq;do
  run_phase "$i-$arm" "../raw/round-$i-$arm.log" env MA3279_ROOT="$r/ma3279/tmp/fixture" MA3279_ROUND="$i" MA3279_ARM="$arm" ../tmp/pairs.test -test.v -test.run '^TestMA3291ActualProofPhase$' -test.timeout=120s
 done
done
python3 "$r/run-tools/compare-heldout-pairs.py" ../raw/round-*.log --tag 'MA3291 exact' --counts 18 --metrics 'alloc,mallocs,wall' --proof 'verified,fixture' --arms '1,2' >../raw/pairs.json
printf '0\n' >../run.exit

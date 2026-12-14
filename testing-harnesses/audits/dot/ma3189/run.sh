#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3189/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3186/src/zeros3.go)" = 54d795831684bb2321d4b7fdb6d1b3232e98f1b1
test "$(cat ma3188/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3189/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3189/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3189/src/$n";done
ln -sfn "$r/ma3186/src/zeros3_fb02_fuzz_test.go" ma3189/src/
test ! -L ma3189/src/zeros3.go
python3 ma3188/generate.py ma3186/src/zeros3.go ma3189/src/zeros3.go
python3 ma3189/generate-test.py ma3188/native_test.go ma3189/src/audit_snapshot_heap_test.go
sha256sum -c lr868/archive-inputs.sha256
export MA3188_ROOT="$r"
cd ma3189/src
gofmt -w zeros3.go audit_snapshot_heap_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_snapshot_heap_test.go ../../lr868/archive-inputs.sha256);$GOMAXPROCS"
targets='^TestMA3189(Reproof|Legacy)'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=200s
for lane in focus race;do grep -q 'MA3189 three concurrent legacy' "../raw/$lane.log";done
run_phase build ../raw/build.log go test -c -o ../tmp/heap.test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/heap.test);650MiB"
archives=(lr735/fixture/cmake-4.3.6.tar.gz lr735/fixture/curl-8.24.0.tar.gz lr803/fixture/libarchive-3.8.9.tar.gz)
for round in 1 2;do
 for corpus in 0 1 2;do
  order=(0 1); if [[ $(( (round+corpus)%2 )) == 0 ]];then order=(1 0);fi
  for arm in "${order[@]}";do
    label="$round-$corpus-$arm"
    run_phase "$label" "../raw/$label.log" env GOMEMLIMIT=650MiB MA3189_ARCHIVE="${archives[$corpus]}" MA3188_ARM="$arm" ../tmp/heap.test -test.short -test.v -test.run '^TestMA3189SharedIndexHeap$' -test.timeout=280s
  done
 done
done
grep -h MA3189_RESULT ../raw/[12]-[012]-[01].log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 12
printf '0\n' >../run.exit

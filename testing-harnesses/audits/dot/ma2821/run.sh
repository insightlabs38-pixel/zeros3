#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2821/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2821/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2821/src/;done
python3 ma2821/generate.py ma2667/stage/baseline.go ma2821/src/zeros3.go
cp ma2821/family_test.go ma2821/src/
gofmt -w ma2821/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2821/src/{zeros3.go,family_test.go})"
(cd ma2821/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2821/tmp/runner ma2821/run.sh)"
core='TestMA2821FamilyOrder|TestDF46ColdCarryTransports|TestDF47PlainCarry|TestDF47RawCarry'
(cd ma2821/src;run_phase focused ../raw/focused.log env MA2821_MODE=counts go test -short -v -run "^($core)$" -count=1 -timeout=180s)
run_phase paired ma2821/raw/paired.log bash -c '
set -euo pipefail
for kind in dense fragmented sparse;do
 for i in {0..5};do
  if ((i%2));then arms=(counts stock);else arms=(stock counts);fi
  for a in "${arms[@]}";do
   env MA2821_SHAPE="$kind" MA2821_PAIR="$i" MA2821_MODE="$a" ma2821/tmp/runner -test.v -test.run "^TestMA2821FamilyCosts$" -test.timeout=100s
  done
 done
done'
printf '0\n' >ma2821/run.exit

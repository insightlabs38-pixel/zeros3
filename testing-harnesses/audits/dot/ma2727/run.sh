#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2727/run.exit || exit 0
for n in 2705 2709 2712 2717 2718;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2727/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
stock="$r/ma2705/src/zeros3.go";all="$r/ma2717/src/zeros3.go"
test "$(git hash-object "$stock")" = c0384497b24ef7e1b7c8ce029e976dab1ad9135a
test "$(git hash-object "$all")" = 93d57e925c1334131fa4edbb52558437a5573709
mkdir -p ma2727/stage/{planner,parallel}
cp "$stock" ma2727/stage/planner/zeros3.go
for p in ma2709/reuse-whole-verification-group-scratch.patch ma2712/inplace-verification-reference-buffer.patch;do
 patch --batch --forward --fuzz=0 ma2727/stage/planner/zeros3.go <"$p"
done
test "$(git hash-object ma2727/stage/planner/zeros3.go)" = 8b6b8b81ba5a9401aa001363540dec46a9318ecb
python3 ma2727/parallel_only.py "$all" ma2727/stage/parallel/zeros3.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for v in planner parallel;do
 dst="ma2727/stage/$v/zeros3.go"
 gofmt -w "$dst"
 sha256sum "$dst" >"ma2727/raw/$v-prestamp.sha256"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$dst");$GOMAXPROCS"
 (cd "ma2727/stage/$v"; python3 "$map" zeros3.go
  run_phase "$v-stamp" "../../raw/$v-stamp.log" env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=200s)
 python3 - "$all" "$dst" <<'PY'
from pathlib import Path
import sys
def block(f):
 s=Path(f).read_text();return s.split("// BEGIN rgProducerSums\n",1)[1].split("\n// END rgProducerSums",1)[0]
assert block(sys.argv[1])==block(sys.argv[2])
PY
 git hash-object "$dst" >"ma2727/raw/$v.blob"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$dst");$GOMAXPROCS"
 run_phase "$v-build" "ma2727/raw/$v-build.log" env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "ma2727/tmp/$v" "$dst"
done
(diff -u --label a/zeros3.go --label b/zeros3.go "$all" ma2727/stage/parallel/zeros3.go || [[ $? == 1 ]]) >ma2727/parallel-only-stamped.patch
export MA2718_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz"
export MA2718_CURL_A="$r/lr735/fixture/curl-8.23.0.tar.gz" MA2718_CURL_B="$r/lr735/fixture/curl-8.24.0.tar.gz"
export MA2727_STOCK="$r/ma2705/tmp/build-amd64" MA2727_ALL="$r/ma2717/tmp/build-amd64"
export MA2727_PLANNER="$r/ma2727/tmp/planner" MA2727_PARALLEL="$r/ma2727/tmp/parallel"
sha256sum "$MA2727_STOCK" "$MA2727_PLANNER" "$MA2727_ALL" "$MA2727_PARALLEL" >ma2727/raw/binaries.sha256
for f in "$r"/ma2717/src/{go.mod,*_test.go};do ln -sf "$f" ma2727/src/;done
cp "$all" ma2727/src/zeros3.go
gofmt -w ma2727/variants_test.go
cp ma2718/paired_verify_cli_test.go ma2727/variants_test.go ma2727/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2727/src/{zeros3.go,variants_test.go,paired_verify_cli_test.go} ma2727/raw/binaries.sha256 "$MA2718_CMAKE" "$MA2718_CURL_A" "$MA2718_CURL_B");$GOMAXPROCS"
cd ma2727/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2727WholeVerifyAttribution$' -count=1 -timeout=275s
printf '0\n' >../run.exit

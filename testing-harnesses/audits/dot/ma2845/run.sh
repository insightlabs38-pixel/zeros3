#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2845/run.exit || exit 0
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2845/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
sha256sum -c ma2835/inputs.sha256
sha256sum -c ma2777/raw/archive-input.sha256
export MA2777_ARCHIVES="$r/lr803/fixture"
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2845/src/;done
cp ma2667/stage/baseline.go ma2845/src/zeros3.go
cp ma2845/word_test.go ma2808/publish_test.go ma2777/archive_locator_test.go ma2845/src/
python3 ma2845/scan.py ma2667/stage/baseline.go ma2845/src/lab_scan_test.go
gofmt -w ma2845/src/lab_scan_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2845/src/{zeros3.go,word_test.go,lab_scan_test.go,publish_test.go,archive_locator_test.go})"
[[ -x ma2845/tmp/runner ]] || rm -f -- ma2845/raw/build.log.build.sha256
(cd ma2845/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2845/tmp/runner ma2835/inputs.sha256 ma2845/run.sh recovery-pack-audit/run-pairs.sh)"
pair() {
 local path="$1" kind="$2" fixture="$3" v="$4" i="$5" a
 local -a order=(stock word)
 if ((i%2));then order=(word stock);fi
 for a in "${order[@]}";do
   env MA2845_INPUT="$path" MA2845_KIND="$kind" MA2845_FIXTURE="$fixture" ZEROS3_PACK_FORMAT="$v" MA2845_MODE="$a" MA2845_PAIR="$i" ma2845/tmp/runner -test.v -test.run '^TestMA2845DirectLocator$' -test.timeout=180s || return
 done
}
while read -r digest path;do
 for k in layout locator;do run_audit_pairs ma2845/raw 6 "${digest:0:12}-$k" pair "$path" "$k" existing 2;done
done <ma2835/inputs.sha256
for v in 1 2;do
 for k in layout locator;do run_audit_pairs ma2845/raw 6 "compressed-$v-$k" pair '' "$k" compressed "$v";done
done
printf '0\n' >ma2845/run.exit

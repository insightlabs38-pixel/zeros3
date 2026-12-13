#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2825/run.exit || exit 0
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2825/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2777_ARCHIVES="$r/lr803/fixture"
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
sha256sum -c ma2777/raw/archive-input.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2825/src/;done
python3 ma2822/generate.py ma2667/stage/baseline.go ma2825/tmp/view.go
python3 ma2825/guard.py ma2825/tmp/view.go ma2825/src/zeros3.go
cp ma2825/verify_test.go ma2808/publish_test.go ma2777/archive_locator_test.go ma2825/src/
gofmt -w ma2825/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2825/src/{zeros3.go,verify_test.go,publish_test.go,archive_locator_test.go})"
if [[ ! -x ma2825/tmp/runner ]]; then rm -f -- ma2825/raw/build.log.build.sha256; fi
(cd ma2825/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2825/tmp/runner ma2777/raw/archive-input.sha256 ma2825/run.sh)"
verifier_pair() {
 local v="$1" shape="$2" i="$3" j idx
 local -a arms=(stock narrow peek)
 for j in 0 1 2;do
  if ((i%2));then idx=$(((i+3-j)%3));else idx=$(((i+j)%3));fi
  env ZEROS3_PACK_FORMAT="$v" MA2822_SHAPE="$shape" MA2822_PAIR="$i" MA2822_MODE="${arms[idx]}" ma2825/tmp/runner -test.v -test.run '^TestMA2822Verifier$' -test.timeout=120s || return
 done
}
for v in 1 2;do
 for shape in raw-small raw-page wide-last compressed-small;do
  run_audit_pairs ma2825/raw 6 "$v-$shape" verifier_pair "$v" "$shape"
 done
done
printf '0\n' >ma2825/run.exit

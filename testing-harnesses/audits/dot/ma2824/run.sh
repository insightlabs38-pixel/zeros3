#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock
flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2824/run.exit || exit 0
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2824/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2824/src/;done
python3 ma2820/generate.py ma2667/stage/baseline.go ma2824/tmp/view.go
python3 ma2824/guard.py ma2824/tmp/view.go ma2824/src/zeros3.go
cp ma2824/{plan,applied}_test.go ma2777/archive_locator_test.go ma2824/src/
gofmt -w ma2824/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2824/src/{zeros3.go,plan_test.go,applied_test.go,archive_locator_test.go})"
if [[ ! -x ma2824/tmp/runner ]]; then rm -f -- ma2824/raw/build.log.build.sha256; fi
(cd ma2824/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2824/tmp/runner ma2777/raw/archive-input.sha256 ma2824/run.sh recovery-pack-audit/run-pairs.sh)"
pair() {
 local shape="$1" n="$2" j idx test
 local -a arms=(stock trim views)
 for j in 0 1 2;do
    if ((n%2));then idx=$(((n+3-j)%3));else idx=$(((n+j)%3));fi
    if [[ "$shape" == dense-applied ]];then
       env MA2824_APPLY=1 MA2820_MODE="${arms[idx]}" MA2820_PAIR="$n" ma2824/tmp/runner -test.v -test.run '^TestMA2824DenseApplied$' -test.timeout=180s || return
    else
       env MA2820_SHAPE="$shape" MA2820_MODE="${arms[idx]}" MA2820_PAIR="$n" ma2824/tmp/runner -test.v -test.run '^TestMA2820PlannerCosts$' -test.timeout=100s || return
    fi
 done
}
for s in archive replicated-widths spare-cap dense-applied;do run_audit_pairs ma2824/raw 6 "$s" pair "$s";done
printf '0\n' >ma2824/run.exit

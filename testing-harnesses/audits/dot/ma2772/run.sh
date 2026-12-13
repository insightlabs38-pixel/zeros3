#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2771/run.exit ]] || grep -q 'phase .* exited' ma2771/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2772/run.exit || exit 0
test "$(cat ma2766/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
src="$r/ma2761/tmp/fixture"
test -f "$src/.ma2761-ready"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2772/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2772/src/;done
python3 ma2766/generate.py "$owner" ma2772/src/zeros3.go
gofmt -w ma2772/{full_verify_history_test.go,src/zeros3.go}
cp ma2761/small_pin_holdout_test.go ma2772/full_verify_history_test.go ma2772/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2772/src/{zeros3.go,full_verify_history_test.go,small_pin_holdout_test.go});$GOMAXPROCS"
cd ma2772/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
f="$r/ma2772/tmp/fixture"
if [[ ! -f "$f/.ma2772-ready" ]];then
 if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
 rm -f ../raw/seed.log.seed.sha256
 export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner "$r/ma2761/raw/input-group-inventory.txt")"
 run_phase seed ../raw/seed.log env MA2766_MODE=stock MA2772_SOURCE="$src" MA2772_BUILD="$f" ../tmp/runner -test.v -test.run '^TestMA2772BuildValidHistory$' -test.timeout=240s
 grep -q 'records=56832 live=1536' ../raw/seed.log
 touch "$f/.ma2772-ready"
fi
(cd "$f";find bodies/groups -type f -name '*.zrg' -print0|sort -z|xargs -0 -r sha256sum) >../raw/frozen-group.sha256
export MA2772_FIXTURE="$f"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh ../raw/frozen-group.sha256)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 2); arms=(stock direct reuse)
 for k in {0..5};do
  for off in "${order[@]}";do
   if ((k%2==0));then i=$(((k+off)%3));else i=$(((k+3-off)%3));fi
   env MA2766_MODE="${arms[i]}" MA2772_PAIR="$k" ../tmp/runner -test.v -test.run "^TestMA2772WholeVerifyHistory$" -test.timeout=180s
  done
 done'
printf '0\n' >../run.exit

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3382/upstream/zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
test ! -f ma3716/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3716/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export MA3716_ROOT="$PWD/ma3716/tmp"
# Use the exact sealed earlier fixture where present; persist
# any regenerated seed only in this phase's own workspace.
for f in large small;do
 if [[ ! -e "$MA3716_ROOT/seed-$f" && -s "ma3688/tmp/seed-$f/journal.sha256" ]];then
  cp -a "ma3688/tmp/seed-$f" "$MA3716_ROOT/seed-$f"
 fi
done
export TMPDIR="$PWD/ma3716/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$PWD"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3716/src/;done
python3 ma3716/generate.py ma3382/upstream/zeros3.go ma3716/src/zeros3.go
cp ma3716/ma3716_test.go ma3716/src/audit_history_prune_typed_test.go
cd ma3716/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS"
targets='^TestMA3716CachePhysical$'
run_executable_phase normal-build ../raw/normal-build.log ../tmp/probe-normal env GOMAXPROCS=4 go test -c -o ../tmp/probe-normal
run_executable_phase race-build ../raw/race-build.log ../tmp/probe-race env GOMAXPROCS=4 go test -race -c -o ../tmp/probe-race
if [[ ! -s ../tmp/seed-large/journal.sha256 ]];then
 ../tmp/probe-normal -test.short -test.v -test.run '^TestMA3716Seed$' -test.count=1 -test.timeout=350s
fi
if [[ ! -s ../tmp/seed-small/journal.sha256 ]];then
 MA3716_RACE=1 ../tmp/probe-normal -test.short -test.v -test.run '^TestMA3716Seed$' -test.count=1 -test.timeout=150s
fi
cat ../tmp/seed-{large,small}/journal.sha256 >../raw/seed-journals.sha256
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/probe-{normal,race} ../raw/seed-journals.sha256)"
run_phase focus ../raw/focus.log ../tmp/probe-normal -test.short -test.v -test.run "$targets" -test.count=1 -test.timeout=420s
run_phase race ../raw/race.log env MA3716_RACE=1 ../tmp/probe-race -test.short -test.v -test.run "$targets" -test.count=1 -test.timeout=460s
for p in focus race;do test "$(grep -c 'MA3716 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit

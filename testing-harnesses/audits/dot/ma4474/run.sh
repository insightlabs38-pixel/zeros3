#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4474/run.exit || exit 0
test "$(cat ma4472/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4474/{old,new,raw}
tmp="$(mktemp -d /tmp/zs-cross-reader.XXXXXX)"
physical="$root/ma4474/work"
mkdir -p "$physical"
trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4474_FIXTURES="$tmp/fixtures"
python3 ma4468/materialize.py "$MA4474_FIXTURES" >ma4474/raw/wide.log
python3 ma4464/materialize.py "$tmp/small" >ma4474/raw/small.log
cp "$tmp/small/arrival-bloom-0-0.parquet" "$MA4474_FIXTURES/small.parquet"
cp owner-df117118/upstream/zeros3.go ma4474/old/zeros3.go
cp ma4472/src/zeros3.go ma4474/new/zeros3.go
test "$(git hash-object ma4474/new/zeros3.go)" = "$(cat ma4472/raw/engine.blob)"
cp ma4474/producer.go ma4474/new/shape_test.go
cp ma4474/check.go ma4474/old/shape_test.go
fixturesKey="$(go version);$(git hash-object ma4474/{old,new}/zeros3.go)"
fixturesEnd="$(cd "$MA4474_FIXTURES";sha256sum *.parquet)"
baseProducerKey="$fixturesKey
$(git hash-object ma4474/producer.go);$fixturesEnd"
baseReaderKey="$fixturesKey
$(git hash-object ma4474/check.go);$fixturesEnd"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 export MA4474_WRITER="$physical/write-$p" MA4474_BASE="$physical/control-$p"
 mkdir -p "$MA4474_WRITER" "$MA4474_BASE"
 export AUDIT_INPUT_KEY="$baseProducerKey"
 cd "$root/ma4474/new"
 marker="../raw/producer-$p.log.producer-$p.sha256"
 if ! test -s "$MA4474_WRITER/FORMAT.json"; then
  # A disconnected runner may lose the fixture even if the producer
  # receipt survived. Restore just its input store in that case.
  if test -f "$marker";then mv -- "$marker" "$marker.input-missing";fi
 elif ! test -f "$marker";then
  # Never reuse a partial synthetic writer from a failed attempt.
  mv -- "$MA4474_WRITER" "$MA4474_WRITER.incomplete.$(date +%s)"
  mkdir -p "$MA4474_WRITER"
 fi
 run_phase "producer-$p" "../raw/producer-$p.log" go test "${args[@]}" -count=1 -run '^TestMA4474Producer$' -v zeros3.go shape_test.go
 export AUDIT_INPUT_KEY="$baseReaderKey"
 cd "$root/ma4474/old"
 # Immutable input from the completed producer survives reader retries.
 if ! test -f "../raw/$p.log.$p.sha256" && test -f "$MA4474_BASE/FORMAT.json";then
  mv -- "$MA4474_BASE" "$MA4474_BASE.incomplete.$(date +%s)"
  mkdir -p "$MA4474_BASE"
 fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run '^TestMA4474PristineReader$' -v zeros3.go shape_test.go
 grep -q 'MA4474 signed pristine native structural reads=' "../raw/$p.log"
done
printf '0\n' >../run.exit

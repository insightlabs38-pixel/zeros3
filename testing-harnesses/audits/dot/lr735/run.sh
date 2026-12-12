#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr735/run.exit ] || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2
test "$(git hash-object recovery-df84-85-1e83878/zeros3.go)" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr735/fixture; sha256sum -c ../raw/archives.sha256)
python3 lr735/generate.py recovery-df84-85-1e83878/zeros3.go lr735/tmp/scanner.go
go build -p=1 -o lr735/tmp/scanner lr735/tmp/scanner.go
cd lr735
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/scanner.go raw/archives.sha256)"
for x in curl-8.23.0 curl-8.24.0 cmake-4.3.5 cmake-4.3.6; do
 for mode in gzip plain; do
   if [ ! -s "tmp/$x-$mode.refs" ] && [ -s "raw/$x-$mode.log.cut.sha256" ]; then
     # Regenerate the missing derived byte list only; preserve its certified receipt.
     rebuilt="$(mktemp tmp/ref-rebuild.XXXXXX)"
     ./tmp/scanner "fixture/$x.tar.gz" "$mode" "tmp/$x-$mode.refs" >"$rebuilt"
     cmp "$rebuilt" "raw/$x-$mode.log"
     rm -f -- "$rebuilt"
   else
     run_phase cut "raw/$x-$mode.log" ./tmp/scanner "fixture/$x.tar.gz" "$mode" "tmp/$x-$mode.refs"
   fi
 done
done
sha256sum tmp/*.refs >raw/references.sha256
python3 measure.py >raw/holdouts.csv
printf '0\n' >run.exit

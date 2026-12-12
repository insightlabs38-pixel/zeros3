#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr740/run.exit ] || exit 0
. ./run-tools/run_phase.sh
base=recovery-df84-85-1e83878/zeros3.go
test "$(git hash-object "$base")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
test "$(cat lr737/run.exit)" = 0
(cd lr735; sha256sum -c raw/references.sha256)
(cd lr737; (cd ..; sha256sum -c lr737/raw/references.sha256))
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
python3 lr735/generate.py "$base" lr740/tmp/scanner.go
go build -p=1 -o lr740/tmp/scanner lr740/tmp/scanner.go
python3 lr740/fixture.py lr621/corpus/nginx-1.28.3.tar.gz lr740/tmp >lr740/raw/inputs.sha256
sha256sum -c lr740/raw/inputs.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr740/tmp/scanner.go lr740/raw/inputs.sha256)"
for p in lr740/tmp/*.bin; do
 n="$(basename "${p%.bin}")"
 run_phase cut "lr740/raw/$n.cut.log" lr740/tmp/scanner "$p" plain "${p%.bin}.refs"
done
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum lr740/schedule.py lr736/measure.py lr737/raw/{references.sha256,gzip-chrono.json} lr736/raw/cmake-gzip.json)"
run_phase compare lr740/raw/model.csv python3 lr740/schedule.py
test "$(wc -l <lr740/raw/model.csv)" = 33
printf '0\n' >lr740/run.exit

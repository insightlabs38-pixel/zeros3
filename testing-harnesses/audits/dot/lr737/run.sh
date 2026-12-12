#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr737/run.exit ] || exit 0
. ./run-tools/run_phase.sh
old=recovery-df84-85-1e83878/zeros3.go
base=recovery-df87-16a1be9/zeros3.go
test "$(git hash-object "$old")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
test "$(git hash-object "$base")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
(cd lr737/fixture; sha256sum -c ../raw/archives.sha256)
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH"
python3 lr735/generate.py "$old" lr737/tmp/scanner.go
python3 lr736/generate.py "$base" lr737/tmp/planner.go
sed 's/len(os.Args)!=3/len(os.Args)<3/; s/need two ordered CDC reference files/need at least two ordered CDC reference files/' lr736/trace.go >lr737/tmp/trace.go
go build -p=1 -o lr737/tmp/scanner lr737/tmp/scanner.go
go build -p=1 -o lr737/tmp/trace lr737/tmp/{trace.go,planner.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr737/tmp/{scanner.go,planner.go,trace.go} lr737/raw/archives.sha256)"
for i in {19..24}; do
 p="lr737/fixture/curl-8.$i.0.tar.gz"
 out="lr737/tmp/curl-$i"
 for mode in plain gzip; do
   run_phase cut "lr737/raw/curl-$i-$mode.log" lr737/tmp/scanner "$p" "$mode" "$out-$mode.refs"
 done
done
for mode in plain gzip; do
 for order in chrono reverse mixed; do
   case "$order" in
    chrono) list=(19 20 21 22 23 24);;
    reverse) list=(24 23 22 21 20 19);;
    mixed) list=(22 19 24 20 23 21);;
   esac
   paths=();for i in "${list[@]}";do paths+=("lr737/tmp/curl-$i-$mode.refs");done
   run_phase trace "lr737/raw/$mode-$order.json" lr737/tmp/trace "${paths[@]}"
 done
done
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum lr736/measure.py lr737/raw/*.json)"
run_phase model lr737/raw/holdouts.csv python3 lr736/measure.py lr737/raw/{plain,gzip}-*.json
test "$(wc -l <lr737/raw/holdouts.csv)" = 49
sha256sum lr737/tmp/*.refs >lr737/raw/references.sha256
sha256sum lr737/raw/*.{json,csv} >lr737/raw/results.sha256
printf '0\n' >lr737/run.exit

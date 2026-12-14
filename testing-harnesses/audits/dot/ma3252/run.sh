#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3252/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3242/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3252/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3252/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3252/src/$n";done
test ! -L ma3252/src/zeros3.go
cp "$r/ma3242/src/zeros3.go" ma3252/src/zeros3.go
python3 ma3252/seed.py ma3242/src/audit_cli_stats_test.go ma3252/src/audit_stats_cli_workload_test.go
cd ma3252/src
gofmt -w audit_stats_cli_workload_test.go
stamp="$(sha256sum zeros3.go audit_stats_cli_workload_test.go|sha256sum)"
base=()
for n in 2048 8192;do
 export MA3252_FIXTURE="$r/ma3252/tmp/store-$n-${stamp:0:16}" MA3252_ROWS="$n"
 export MA3252_UNIQUE=0; if [[ "$n" == 8192 ]];then export MA3252_UNIQUE=1;fi
 base+=("$MA3252_FIXTURE")
 tag="../raw/seed-$n.log.seed-$n.sha256"
 # Never delete or reseed an unknown directory. If a failed attempt left
 # an incomplete store, keep it as evidence and move to a new epoch.
 if [[ -e "$MA3252_FIXTURE" && ! -f "$tag" ]];then
  export MA3252_FIXTURE="$MA3252_FIXTURE-retry-$(date -u +%s)"
  base[-1]="$MA3252_FIXTURE"
 elif [[ -f "$tag" && ! -s "$MA3252_FIXTURE/FORMAT.json" ]];then
  export MA3252_FIXTURE="$(sed -n 's/^MA3252 fixture-path=//p' "../raw/seed-$n.log")"
  base[-1]="$MA3252_FIXTURE"
  test -s "$MA3252_FIXTURE/FORMAT.json"
 fi
 export AUDIT_INPUT_KEY="$(go version);$stamp;$MA3252_FIXTURE;$n"
 run_phase "seed-$n" "../raw/seed-$n.log" bash -c 'go test -v -run "^TestMA3252CLISeed$" -count=1 -timeout=370s && printf "MA3252 fixture-path=%s\n" "$MA3252_FIXTURE"'
 test -s "$MA3252_FIXTURE/FORMAT.json"
done
export AUDIT_INPUT_KEY="$(go version);$stamp;$(sha256sum ../bench.py ../../ma3242/tmp/{stock-amd64,build-amd64});${base[*]}"
run_phase bench ../raw/bench.jsonl python3 ../bench.py ../../ma3242/tmp/stock-amd64 ../../ma3242/tmp/build-amd64 "${base[@]}"
test "$(wc -l <../raw/bench.jsonl)" = 216
printf '0\n' >../run.exit

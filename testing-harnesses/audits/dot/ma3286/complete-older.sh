#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
if [[ ! -s ma3286/raw/race.log && "$(grep -c 'MA3286 paired round=' ma3286/raw/focus.log)" == 90 ]];then
  exec bash ma3286/run.sh
fi
if [[ ! -s ma3286/raw/race.log ]]; then
 (
 exec 9>native-stage-0329.lock; flock -w 7200 9
 . ./run-tools/run_phase.sh
 test "$(grep -c 'MA3286 paired round=' ma3286/raw/focus.log)" = 60
 test "$(sha256sum ma3286/raw/focus.log|cut -d' ' -f1)" = "$(awk '{print $2}' ma3286/raw/focus.log.focus.sha256)"
 if [[ ! -f ma3286/src/zeros3.go ]];then
  mkdir -p ma3286/{src,tmp}
  for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3286/src/;done
  for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3286/src/$n";done
  python3 ma3282/generate.py ma3266/src/zeros3.go ma3286/src/zeros3.go
  python3 ma3282/build-test.py ma3275/ma3275_test.go ma3286/src/audit_deferred_promotion_test.go
  cp ma3284/ma3284_test.go ma3286/src/audit_natural_replay_test.go
  sed 's/, "unique-spread"//' ma3286/ma3286_test.go >ma3286/src/audit_counterbalanced_read_test.go
  cp ma3266/src/{zeros3_df98_test.go,audit_hedge_clean_test.go} ma3286/src/
  "$d/toolchain/go/bin/gofmt" -w ma3286/src/{zeros3.go,audit_*_test.go}
 fi
 test "$(git hash-object ma3286/src/zeros3.go)" = 182057cf5b249dc08d6056e1f1b79a8fe7395de5
 test "$(git hash-object ma3286/src/audit_counterbalanced_read_test.go)" = cc46c0c04ce851a02ddc9b7b1157948a09d59b2b
 test "$(git hash-object ma3286/src/audit_natural_replay_test.go)" = 1965e5cfd2ef4403fb8fbbc9a4e6e776c3bc67e3
 tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
 export TMPDIR="$r/ma3286/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
 cd ma3286/src
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
 run_phase race ../raw/race.log go test -short -race -v -run '^TestMA3286CounterbalancedReplays$' -count=1 -timeout=380s
 test "$(grep -c 'MA3286 paired round=' ../raw/race.log)" = 60
 )
fi
bash ma3286/run-unique.sh
printf '0\n' >ma3286/run.exit

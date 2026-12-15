#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD";parent="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
for m in 3620 3628 3644 3646 3648;do test "$(cat ma$m/run.exit)" = 0;done
test ! -f ma3650/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$parent/cache" --min-free 2350000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3650/{stock,candidate,tmp,raw}
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$buildtmp"' EXIT
export TMPDIR="$root/ma3650/tmp" GOTMPDIR="$buildtmp" GOTOOLCHAIN=local GOCACHE="$parent/cache" PATH="$parent/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export MA3650_ROOT="$root/ma3650/tmp"
test "$(git hash-object ma3382/upstream/zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
cp ma3382/upstream/zeros3.go ma3650/stock/zeros3.go
python3 ma3650/generate.py ma3382/upstream/zeros3.go ma3650/candidate/zeros3.go
for build in stock candidate;do
 for f in "$root"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "ma3650/$build/";done
 cp ma3650/ma3650_test.go "ma3650/$build/audit_whole_prune_integration_test.go"
 if [[ "$build" == candidate ]];then gofmt -w "ma3650/$build/zeros3.go";fi
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3382/owner-root.json "ma3650/$build/zeros3.go" ma3650/ma3650_test.go);$GOMAXPROCS"
 (
  cd "ma3650/$build"
  run_executable_phase "$build" "../raw/$build.log" "../tmp/$build" go test -c -o "../tmp/$build"
 )
done
if [[ ! -s "$MA3650_ROOT/fixtures/seed.json" ]];then
 test ! -e "$MA3650_ROOT/fixtures" # partially copied data must not silently replace an exact seed
 out="$(mktemp "$root/ma3650/raw/seed.log.attempt.XXXXXX")"
 "$MA3650_ROOT/stock" -test.short -test.v -test.run '^TestMA3650Seed$' -test.count=1 -test.timeout=160s >"$out" 2>&1
 test -s "$MA3650_ROOT/fixtures/seed.json"
 mv -- "$out" ma3650/raw/seed.log
fi
cp "$MA3650_ROOT/fixtures/seed.json" ma3650/raw/seed-witness.json
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3650/raw/seed-witness.json "$MA3650_ROOT/stock" "$MA3650_ROOT/candidate");$GOMAXPROCS"
for r in 0 1 2;do
 order=(0 1 2)
 if ((r%2));then order=(2 1 0);fi
 for m in "${order[@]}";do
  bin=stock
  if [[ "$m" = 1 ]];then bin=candidate;fi
  (
   cd "ma3650/$bin"
   run_phase "r$r-m$m" "../raw/r$r-m$m.log" env MA3650_MODE="$m" MA3650_ROUND="$r" "$MA3650_ROOT/$bin" -test.short -test.v -test.run '^TestMA3650Run$' -test.count=1 -test.timeout=180s
  )
 done
done
cat ma3650/raw/r[0-2]-m[0-2].log >ma3650/raw/ordered.log
python3 ma3650/check.py ma3650/raw/ordered.log >ma3650/raw/comparability.json
printf '0\n' >ma3650/run.exit

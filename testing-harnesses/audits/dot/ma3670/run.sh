#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD";parent="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
for m in 3620 3628 3644 3646 3648;do test "$(cat ma$m/run.exit)" = 0;done
test ! -f ma3670/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$parent/cache" --min-free 2350000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3670/{stock,candidate,tmp,raw}
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$buildtmp"' EXIT
export TMPDIR="$root/ma3670/tmp" GOTMPDIR="$buildtmp" GOTOOLCHAIN=local GOCACHE="$parent/cache" PATH="$parent/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export MA3670_ROOT="$root/ma3670/tmp"
test "$(git hash-object ma3382/upstream/zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
python3 ma3650/generate.py ma3382/upstream/zeros3.go ma3670/stock/zeros3.go
if [[ ! -e ma3670/tmp/fixtures && -s ma3650/tmp/fixtures/seed.json ]];then cp -a ma3650/tmp/fixtures ma3670/tmp/fixtures;fi
python3 ma3670/generate.py ma3382/upstream/zeros3.go ma3670/candidate/zeros3.go
for build in stock candidate;do
 for f in "$root"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "ma3670/$build/";done
 cp ma3670/ma3670_test.go "ma3670/$build/audit_whole_prune_integration_test.go"
 gofmt -w "ma3670/$build/zeros3.go"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3382/owner-root.json "ma3670/$build/zeros3.go" ma3670/ma3670_test.go);$GOMAXPROCS"
 (
  cd "ma3670/$build"
  run_executable_phase "$build" "../raw/$build.log" "../tmp/$build" go test -c -o "../tmp/$build"
 )
done
if [[ ! -s "$MA3670_ROOT/fixtures/seed.json" ]];then
 test ! -e "$MA3670_ROOT/fixtures" # partially copied data must not silently replace an exact seed
 out="$(mktemp "$root/ma3670/raw/seed.log.attempt.XXXXXX")"
 "$MA3670_ROOT/stock" -test.short -test.v -test.run '^TestMA3670Seed$' -test.count=1 -test.timeout=160s >"$out" 2>&1
 test -s "$MA3670_ROOT/fixtures/seed.json"
 mv -- "$out" ma3670/raw/seed.log
fi
cp "$MA3670_ROOT/fixtures/seed.json" ma3670/raw/seed-witness.json
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3670/raw/seed-witness.json "$MA3670_ROOT/stock" "$MA3670_ROOT/candidate");$GOMAXPROCS"
for r in 0 1 2;do
 order=(0 1 2)
 if ((r%2));then order=(2 1 0);fi
 for m in "${order[@]}";do
  bin=stock
  if [[ "$m" = 1 ]];then bin=candidate;fi
  (
   cd "ma3670/$bin"
   run_phase "r$r-m$m" "../raw/r$r-m$m.log" env MA3670_MODE="$m" MA3670_ROUND="$r" "$MA3670_ROOT/$bin" -test.short -test.v -test.run '^TestMA3670Run$' -test.count=1 -test.timeout=180s
  )
 done
done
cat ma3670/raw/r[0-2]-m[0-2].log >ma3670/raw/ordered.log
python3 ma3670/check.py ma3670/raw/ordered.log >ma3670/raw/comparability.json
printf '0\n' >ma3670/run.exit

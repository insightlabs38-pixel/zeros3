#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../..";r="$PWD";d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" MA649_LIVE_SEED="$r/ma649/live/seed"
for a in base combined;do
 cp ma649/live/ownership_linux_test.go "ma649/$a/ma649_live_linux_test.go"
 (cd "ma649/$a"; go test -c -o "../live/$a.test") >"ma649/live/$a.compile.log" 2>&1
done
(cd ma649/base; MA649_BUILD_LIVE_SEED=1 ../live/base.test -test.run '^TestMA649BuildLiveSeed$' -test.v -test.count=1) >ma649/live/seed.log 2>&1
for a in base combined; do
 (cd "ma649/$a"; "../live/$a.test" -test.run '^TestMA649LiveOffloadOwnership$' -test.v -test.count=2) >"ma649/live/$a.log" 2>&1
done
diff -u <(sed -n 's/.*MA649 live/MA649 live/p' ma649/live/base.log) <(sed -n 's/.*MA649 live/MA649 live/p' ma649/live/combined.log)

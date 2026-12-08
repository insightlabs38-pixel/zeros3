#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma677/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma677/tmp" MA674_STOCK="$r/df55/zeros3.go" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma677/filesystem.txt
(cd ma677/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma677/producer-update.log 2>&1
(cd ma677/source;go test -c -o ../screen.test)>ma677/compile.log 2>&1
(cd ma677/source;../screen.test -test.v -test.run '^(TestDF45ProducerIdentity|TestMA677JointCacheUpgradeCost|TestDF24PlanCacheDamage|TestMA676PooledInflateResetsAfterFailure)$' -test.count=2)>ma677/qualify.log 2>&1
for mode in base pooled alias;do
 for cohort in typebox vuecore;do
  (cd ma677/source;MA677_MODE="$mode" MA677_MANIFEST="$r/lr337/corpus/$cohort/manifest.tsv" ../screen.test -test.v -test.run '^TestMA677AuthenticWarmPlans$' -test.count=2)>"ma677/$cohort.$mode.log" 2>&1
 done
done

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma679/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma679/tmp" MA679_STOCK="$r/df55/zeros3.go" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma679/filesystem.txt
(cd ma679/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma679/producer-update.log 2>&1
(cd ma679/source;go test -race -c -o ../screen.test)>ma679/compile.log 2>&1
(cd ma679/source;../screen.test -test.v -test.run '^(TestDF45ProducerIdentity|TestDF24PlanCacheDamage|TestMA679ConcurrentPlanCodecsAreExact|TestDF45ValueAdmission)$' -test.count=1)>ma679/qualify.log 2>&1
for cohort in typebox vuecore;do
 (cd ma679/source;MA679_MANIFEST="$r/lr337/corpus/$cohort/manifest.tsv" ../screen.test -test.v -test.run '^TestMA679AuthenticWarmPlans$' -test.count=1)>"ma679/$cohort.log" 2>&1
done
(cd ma679/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma679/standalone.log 2>&1
(cd ma679/source;sha256sum zeros3.go ../zeros3)>ma679/checksums.txt

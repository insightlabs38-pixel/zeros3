#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma688/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2350*1024*1024)) || exit 4
export TMPDIR="$r/ma688/tmp" PATH="$d/toolchain/go/bin:$PATH" MA657_CORPUS="$r/lr330/corpus" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma688/filesystem.txt
(cd ma688/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma688/producer-update.log 2>&1
(cd ma688/source;go test -race -v -run '^(TestDF45ProducerIdentity|TestDF24PlanCacheDamage|TestMA679ConcurrentPlanCodecsAreExact|TestMA666TailChargeInNativeStock|TestMA673ScratchDoesNotAliasReturnedPages|TestDF55DeepVerifySeedsDiskCache|TestMA650VerifyFillsReopenedCacheAtPressure)$' -count=1)>ma688/qualification.log 2>&1
(cd ma688/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma688/standalone.log 2>&1
(cd ma688/source;sha256sum zeros3.go ../zeros3)>ma688/checksums.txt

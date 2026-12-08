#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma697/tmp
avail=$(df -B1 --output=avail "$r"|tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma697/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma697/filesystem.txt
(cd ma697/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma697/producer-update.log 2>&1
(cd ma697/source;go test -c -o ../screen.test)>ma697/compile.log 2>&1
(cd ma697/source;../screen.test -test.v -test.run '^(TestMA697PlanParamsByteExact|TestDF45ProducerIdentity|TestDF24PlanCacheDamage|TestDF45ValueAdmission)$' -test.count=1)>ma697/qualify.log 2>&1
(cd ma697/source;../screen.test -test.run '^$' -test.bench '^BenchmarkMA697Params$' -test.benchmem -test.benchtime=130ms -test.count=4)>ma697/benchmark.log 2>&1
(cd ma697/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma697/standalone.log 2>&1
(cd ma697/source;sha256sum zeros3.go ../zeros3)>ma697/checksums.txt

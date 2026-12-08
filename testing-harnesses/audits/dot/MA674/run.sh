#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma674/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma674/tmp" MA674_STOCK="$r/df55/zeros3.go" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma674/filesystem.txt
(cd ma674/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma674/producer-update.log 2>&1
(cd ma674/source;go test -v -run '^(TestMA674ByteIdenticalPoolUpgradeCost|TestDF45ProducerIdentity|TestDF24PlanCacheDamage|TestDF45ValueAdmission)$' -count=2)>ma674/qualification.log 2>&1

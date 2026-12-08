#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma666/tmp
export TMPDIR="$r/ma666/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma666/filesystem.txt
(cd ma666/control;MA666_NATIVE_REFERENCE=1 go test -v -run '^TestMA666TailChargeInNativeStock$' -count=2)>ma666/reference.log 2>&1
(cd ma666/source;go test -race -v -run '^(TestMA666TailChargeInNativeStock|TestDF23DiskCacheRestart|TestDF55DeepVerifySeedsDiskCache)$' -count=2)>ma666/candidate.log 2>&1
(cd ma666/source;go vet ./...;go build -o ../zeros3 zeros3.go)>ma666/standalone.log 2>&1

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma806/qualify.exit.tmp; mv -f ma806/qualify.exit.tmp ma806/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma806/tmp"
sha256sum -c ma806/raw/timeout-source.sha256
cmp ma806/reconstruct/zeros3.go ma806/source/zeros3.go
for t in TestMA806BoundedRingMatchesNativeWalk TestMA806NativeSeekHeldOutSpans TestZstdReachTableIsProven; do grep -q "^--- PASS: $t " ma806/raw/qualify-timeout-summary.log;done
(cd ma806/source;go test -race -short -v -run '^TestRepCodecSeekIndexIntegrity$' -count=1 -timeout=100s)>ma806/raw/qualify-integrity.log 2>&1
(cd ma806/source;go test -race -short -v -run '^TestRepCodecSeekableRanges$/^(sequential|parallel)$/^text\.l19\.zst$' -count=1 -timeout=125s)>ma806/raw/qualify-scoped-ranges.log 2>&1
(cd ma806/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma806/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma806/zeros3.arm64 zeros3.go)>ma806/raw/build.log 2>&1
sha256sum df63/zeros3.go ma806/source/zeros3.go ma806/zeros3.amd64 ma806/zeros3.arm64 >ma806/raw/SHA256SUMS

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma669/tmp
export TMPDIR="$r/ma669/tmp" MA649_LIVE_SEED="$r/ma649/live/seed" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma669/filesystem.txt
(cd ma655/selection;git apply --check "$r/ma669/ma669-from-ma655.patch")
(cd ma669/source;go test -race -v -run '^(TestDF45ProducerIdentity|TestMA666TailChargeInNativeStock|TestMA649LiveOffloadOwnership|TestMA650VerifyFillsReopenedCacheAtPressure|TestMA654CleanWorkerScratch|TestDF23DiskCacheRestart|TestDF55DeepVerifySeedsDiskCache|TestDF22RemoteOffloadReadRecallCollect)$' -count=1)>ma669/qualification.log 2>&1
(cd ma669/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma669/standalone.log 2>&1
(cd ma669/source;sha256sum zeros3.go ../zeros3)>ma669/checksums.txt

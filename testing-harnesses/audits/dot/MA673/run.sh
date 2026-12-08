#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma673/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma673/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma673/filesystem.txt
if grep -q 'fingerprint_changed=true' ma673/producer-closure-delta.log; then echo 'Existing producer fingerprints changed; retain scope, no source-only refresh' >&2;exit 4; fi
bash ma672/refresh-source.sh df55/zeros3.go ma673/source/zeros3.go>ma673/source-refresh.log
(cd ma673/source;go test -race -v -run '^(TestMA673ScratchDoesNotAliasReturnedPages|TestMA668GroupSigned|TestDF45ProducerIdentity|TestDF55DeepVerifySeedsDiskCache)$' -count=1)>ma673/qualification.log 2>&1
(cd ma673/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma673/standalone.log 2>&1
(cd ma673/source;sha256sum zeros3.go ../zeros3)>ma673/checksums.txt

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
test -f ma699/run.exit
# A failed stock matrix is prerequisite, not evidence by itself:
# require an actual full-file-sync orphan observed still allocated.
grep -Eq 'cut=file-sync .*staging_after=[1-9][0-9]+' ma699/matrix.log || exit 6
mkdir -p ma700/tmp
avail=$(df -B1 --output=avail "$r"|tail -1);test "$avail" -ge $((2300*1024*1024))||exit 4
export TMPDIR="$r/ma700/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma700/filesystem.txt
(cd ma700/source;go test -race -c -o ../screen.test)>ma700/compile.log 2>&1
(cd ma700/source;../screen.test -test.v -test.run '^(TestMA700BallastProcessCuts|TestMA700LiveStagingLease|TestMA700SpecialFileIsNotOrphan|TestDF55SpaceBallastLifecycle)$' -test.timeout=50s -test.count=2)>ma700/matrix.log 2>&1
(cd ma700/clean;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma700/producer-update.log 2>&1
(cd ma700/clean;go test -v -run '^(TestDF45ProducerIdentity|TestDF55SpaceBallastLifecycle)$' -count=1)>ma700/clean-guard.log 2>&1
(cd ma700/clean;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go;sha256sum zeros3.go ../zeros3)>ma700/standalone.log 2>&1

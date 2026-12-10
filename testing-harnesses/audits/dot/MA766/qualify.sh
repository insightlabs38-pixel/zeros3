#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma766/tmp"
gofmt -w ma766/qual/{zeros3.go,ma766_qual_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go ma754/source/zeros3.go ma766/qual/zeros3.go >ma766/read-result-after-ma754.patch || test "$?" = 1
(cd ma766/qual;go test -race -v -run '^(TestMA766PagedReadWrapperParity|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageIndexGolden|TestFB02_SnapshotSessionDescribeEqualsFresh|TestFB02_SnapshotSessionRestoreDecodesOnce|TestFB02_SnapshotSessionDeletedMidRestore|TestDF49GraphSnapshotDelete|TestDF45ProducerIdentity)$' -count=1 -timeout=155s)>ma766/raw/qualify.log 2>&1

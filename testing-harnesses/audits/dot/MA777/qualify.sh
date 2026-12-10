#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma777/qualify.exit.tmp; mv -f ma777/qualify.exit.tmp ma777/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma777/tmp"
gofmt -w ma777/qual/{zeros3.go,ma777_qual_test.go}
sum=$(go run tools/rg_source_digest.go -- ma777/qual/zeros3.go)
test "${#sum}" -eq 64
sed -i -E "s/^const rgProducerSource = \"[0-9a-f]*\"/const rgProducerSource = \"$sum\"/" ma777/qual/zeros3.go
grep -Fx "const rgProducerSource = \"$sum\"" ma777/qual/zeros3.go >ma777/raw/producer.log
diff -u --label a/zeros3.go --label b/zeros3.go ma766/qual/zeros3.go ma777/qual/zeros3.go >ma777/size-hint-after-ma766.patch || test "$?" = 1
(cd ma777/qual;go test -race -short -v -run '^(TestMA777OrdinarySizeDrift|TestMA766PagedReadWrapperParity|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageIndexGolden|TestFB02_SnapshotSessionRestoreDecodesOnce|TestFB02_SnapshotSessionDeletedMidRestore|TestDF45ProducerIdentity)$' -count=1 -timeout=155s)>ma777/raw/qualify.log 2>&1

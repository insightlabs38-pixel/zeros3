#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 600 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1635/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1635/src/; done
cp "$base/zeros3.go" ma1635/src/
cp ma1635/ma1635_test.go ma1635/src/
patch --batch --forward --fuzz=0 -d ma1635/src -p1 <ma1635/prior-read-workspace.patch >ma1635/raw/prior-apply.log
python3 ma1635/generate.py ma1635/src/zeros3.go
gofmt -w ma1635/src/{zeros3.go,ma1635_test.go}
cd ma1635/src
set +e
go test -short -v -run '^Test(MA1635MultipartReferences|DF78AssemblyCanonical|DF78ReopenPagedParts)$' -count=1 -timeout=180s >../raw/native.log 2>&1
r=$?
set -e
printf '%s\n' "$r" >../run.exit
exit "$r"

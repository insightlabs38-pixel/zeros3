#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
grep -q '^    --- PASS: TestMA967SQLiteRange/dense-512' ma967/raw/matrix-initial.log
grep -q 'SQLite range .* outside' ma967/raw/matrix-initial.log
sha256sum -c ma967/raw/fixtures.sha >ma967/raw/input-pins.txt
if [ -f ma967/resume.exit ] && [ "$(cat ma967/resume.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma967/resume.exit.tmp;mv ma967/resume.exit.tmp ma967/resume.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma967/tmp"
(cd ma967/src;go test -short -run '^TestMA967SQLiteRange$/^overflow-4096$' -count=1 -v -timeout=180s)>ma967/raw/overflow-recovery.log 2>&1

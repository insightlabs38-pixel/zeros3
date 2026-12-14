#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3098/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3098/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3098/src/;done
test ! -L ma3098/src/zeros3.go
test "$(cat ma3094/run.exit)" = 0
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
mapfile -t rows < <(grep -E '^(da792220|08fcb4bc)' ma3066/raw/binaries.txt)
test "${#rows[@]}" = 2
bins=()
for row in "${rows[@]}";do
 read -r sha blob go sum <<<"$row"
 p="$r/ma3062/tmp/fast-cache/oldbin/$sha-$go"
 test "$(sha256sum "$p"|cut -d' ' -f1)" = "$sum"
 bins+=("$p")
done
cp ma3044/upstream/zeros3.go ma3098/src/zeros3.go
cp ma3098/fence_test.go ma3098/src/audit_fence_test.go
gofmt -w ma3098/src/audit_fence_test.go
cd ma3098/src
export MA3098_OLD_A="${bins[0]}" MA3098_OLD_B="${bins[1]}" ZEROS3_SMALL_OBJECT_STORAGE=off ZEROS3_RECORD_GROUPS=0
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_fence_test.go ../../ma3066/raw/binaries.txt);$GOMAXPROCS"
run_phase replay ../raw/replay.log go test -short -v -run '^TestMA3098OlderGrouped$' -timeout=700s -count=1
grep -q 'MA3098 exact old stock accepts=2 fenced refusals=2' ../raw/replay.log
printf '0\n' >../run.exit

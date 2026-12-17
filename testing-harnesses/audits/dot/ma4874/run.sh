#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma4874/run.exit || exit 0
test "$(cat ma4846/run.exit)" = 0
test "$(cat ma4868/run.exit)" = 0
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4868 >/dev/null
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4846 >/dev/null
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .12 >&2
# A clean full-package compile can exceed 500 MiB of disk churn.
# Do this only while the serial native locks are held.
if (( $(df -m . | awk 'NR==2{print $4}') < 600 )); then
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 900000000 --age-hours 0 >&2
fi
. ./run-tools/native-build-room.sh
native_build_room 760
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-composed-catalog-read.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4874/{stock,src,raw,tmp}
python3 ma4874/generate.py "$base" "$tooltmp/unstamped.go"
cd ma4874/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
cp "$root/ma4846/check.go" "$matrix/zeros3_ma4846_test.go"
cp "$root/ma4868/check.go" "$matrix/zeros3_ma4868_test.go"
out="$root/ma4874"
. "$root/run-tools/select-test-output.sh"
mkdir -p "$out/stores"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA4874_FS="$out/stores"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4846_test.go zeros3_ma4868_test.go);$(sha256sum "$root/owner-df123124/manifest.json")"
 tests='^Test(MA4846SignedConcurrentCatalog|MA4846ScratchHashControls|MA4868SignedColdAndWarmCatalog|MA4868CurrentPageStillRequired|DF89SnapshotMemoFollowsStoredBytes|DF89SnapshotMemoRereadsPages|DF89GraphMarkUsesMemo|DF89HashFileHelpers|DF93SnapshotRootMemo|FB11SnapshotPagesAndPortableCompatibility|SnapshotList_MultipleSnapshotsOrderedByID|SnapshotList_EmptyStore)$'
 original="$AUDIT_INPUT_KEY"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race '-ldflags=-s -w');fi
  phase="owner-$p"
  exe="$(select_test_output "$out/tmp/owner-$p.test" "$out/raw/$p-binary.log" "$p-binary")"
  export AUDIT_INPUT_KEY="$original"
  run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
  run_phase "$phase" "$out/raw/$phase.log" env TMPDIR="$out/stores" "$exe" -test.count=1 -test.v -test.run "$tests"
 done
 exe="$(select_test_output "$out/tmp/owner-focus.test" "$out/raw/focus-binary.log" focus-binary)"
 export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
 run_phase authority-focus "$out/raw/authority-focus.log" env TMPDIR="$out/stores" ZEROS3_G1_RETIRE_ALL=1 "$exe" -test.count=1 -test.v -test.run '^Test(DF89SnapshotMemoFollowsStoredBytes|DF89SnapshotMemoRereadsPages|DF93SnapshotRootMemo)$'

)
. "$root/run-tools/select-cross-output.sh"
for a in amd64 arm64;do
 dst="../tmp/build-$a"
 artifact="$(select_cross_output "$a" "$dst")"
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "$artifact" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "$artifact" zeros3.go
 if [ "$artifact" != "$dst" ]; then
  if [ -L "$dst" ]; then test "$(readlink "$dst")" = "$artifact"; else ln -s "$artifact" "$dst"; fi
  test "$(sha256sum "$dst"|cut -d' ' -f1)" = "$(sha256sum "$artifact"|cut -d' ' -f1)"
 fi
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-composed-catalog-read.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-composed-catalog-read.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-composed-catalog-read.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-composed-catalog-read.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-composed-catalog-read.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit

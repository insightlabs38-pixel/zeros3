#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma4880/run.exit || exit 0
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4878 >/dev/null
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .12 >&2
# A clean full-package compile can exceed 500 MiB of disk churn.
# Do this only while the serial native locks are held.
if (( $(df -m . | awk 'NR==2{print $4}') < 600 )); then
 opts=()
 if [[ ! -e ma4880/raw/focus-binary.log.focus-binary.sha256 ]] &&
    ! compgen -G 'ma4880/raw/focus-binary.log.focus-binary.attempt.*' >/dev/null; then
     opts=(--large-first)
 fi
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 900000000 --age-hours 0 "${opts[@]}" >&2
fi
. ./run-tools/native-build-room.sh
native_build_room 760
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-compact-current-describe.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4880/{stock,src,raw,tmp}
# The pinned owner tests compile a real old release via Git history.
# Restore its two exact blobs from the already verified historical tree.
p7=dfbbc8b95a25814840a124df0b88be3d1ad44008
old="$root/ma4880/historical-fixture"
mkdir -p "$old" "$old/bin"
for file in zeros3.go go.mod; do
 case "$file" in
 zeros3.go) expected=3d508a5bd23206a3f4c67ef3e8859891c1b4bc9b ;;
 go.mod) expected=09e4dd65a72eddfb3bb72c77194adda5226883e4 ;;
 esac
 if [[ ! -f "$old/$file" ]]; then
  curl -fLsS --max-time 30 "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/$p7/$file" -o "$tooltmp/p7-$file"
  test "$(git hash-object "$tooltmp/p7-$file")" = "$expected"
  cp "$tooltmp/p7-$file" "$old/$file"
 fi
 test "$(git hash-object "$old/$file")" = "$expected"
done
export ZEROS3_BINCACHE="$old/bin"
oldbin="$ZEROS3_BINCACHE/$p7-$(go env GOVERSION)"
export AUDIT_INPUT_KEY="$(go version);$p7;$(sha256sum "$old/zeros3.go" "$old/go.mod")"
run_executable_phase historic-binary "$root/ma4880/raw/historic-binary.log" "$oldbin" env GO111MODULE=on go build -C "$old" -o "$oldbin" .
oldhash="$(sha256sum "$oldbin"|cut -d' ' -f1)"
python3 ma4880/generate.py "$base" "$tooltmp/unstamped.go"
cd ma4880/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
cp "$root/ma4880/check.go" "$matrix/zeros3_ma4880_test.go"
out="$root/ma4880"
. "$root/run-tools/select-test-output.sh"
mkdir -p "$out/stores"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA4880_FS="$out/stores"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4880_test.go);$(sha256sum "$root/owner-df123124/manifest.json")"
 tests='^Test(MA4880SignedLengthBoundary|MA4880BoundedWriterAndRefusal|Replicate_DuplicateDigestReferencesTransferOnce|Replicate_NewEndpointsRejectUnauthenticatedRequests|BulkReplicate_FallsBackToV1WhenEitherEndLacksBulk|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|DF121RestoreDifferential|DF121RestoreSnapshotReads)$'
 original="$AUDIT_INPUT_KEY"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race '-ldflags=-s -w');fi
  phase="owner-$p"
  exe="$(select_test_output "$out/tmp/owner-$p.test" "$out/raw/$p-binary.log" "$p-binary")"
  export AUDIT_INPUT_KEY="$original"
  run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe");p7=$oldhash"
  run_phase "$phase" "$out/raw/$phase.log" env TMPDIR="$out/stores" "$exe" -test.count=1 -test.v -test.run "$tests"
 done
 exe="$(select_test_output "$out/tmp/owner-focus.test" "$out/raw/focus-binary.log" focus-binary)"
 export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe");p7=$oldhash"
 run_phase retire-signed "$out/raw/retire-signed.log" env TMPDIR="$out/stores" ZEROS3_G1_RETIRE_ALL=1 "$exe" -test.count=1 -test.v -test.run '^Test(MA4880SignedLengthBoundary|MA4880BoundedWriterAndRefusal)$'
 # Check the *same* three original test groups on the pristine owner.
 # Compare candidate to stock on the entire original selection; preserve
 # raw exits, and do not report a retire-all pass when the fixture fails.
 stock="$tooltmp/retire-stock"
 mkdir -p "$stock"
 for f in "$pin"/*; do
  case "${f##*/}" in
   zeros3.go) cp -- "$f" "$stock/zeros3.go" ;;
   *) ln -s "$f" "$stock/${f##*/}" ;;
  esac
 done
 test "$(git hash-object "$stock/zeros3.go")" = "$(git hash-object "$base")"
 stockbin="$out/tmp/owner-retire-stock.test"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$base" "$root/owner-df123124/manifest.json");no-candidate-tests"
 (cd "$stock"; run_executable_phase stock-retire-binary "$out/raw/stock-retire-binary.log" "$stockbin" env GOGC=30 GOMEMLIMIT=1800MiB go test -c -o "$stockbin" .)
 export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe" "$stockbin" "$out/check-retire-parity.py");p7=$oldhash"
 run_phase authority-differential "$out/raw/authority-differential.log" env TMPDIR="$out/stores" python3 "$out/check-retire-parity.py" "$out/raw" "$stockbin" "$exe"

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
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-compact-current-describe.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-compact-current-describe.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-compact-current-describe.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-compact-current-describe.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-compact-current-describe.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit

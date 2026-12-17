#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df121122/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 3b2c46962e26fab7be202164469df936a8bc9c11
test ! -f ma4760/run.exit || exit 0
python3 run-tools/inspect-checked-phases.py --owner owner-df121122 --require-run-pin --require owner-focus,owner-race ma4758 >/dev/null
python3 run-tools/inspect-checked-phases.py --owner owner-df121122 --require-run-pin --require owner-focus,owner-race ma4756 >/dev/null
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .12 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-remote-raw-contiguous-carry.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4760/{stock,src,raw,tmp}
python3 ma4760/generate.py "$base" "$root/ma4760/group.go" "$tooltmp/unstamped.go"
cd ma4760/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
cp "$root/ma4760/check.go" "$matrix/zeros3_ma4760_test.go"
out="$root/ma4760"
mkdir -p "$out/stores"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA4760_FS="$out/stores"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4760_test.go);$(sha256sum "$root/owner-df121122/manifest.json")"
 tests='^Test(MA4760|DF22RemoteOffload|DF118EconomicCleaner|DF119RemoteProofFaults|DF117QuietPlacementOffloadHold|Repack_CrashPoints)'
 original="$AUDIT_INPUT_KEY"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="owner-$p"
  exe="$out/tmp/owner-$p.test"
  export AUDIT_INPUT_KEY="$original"
  run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" go test "${args[@]}" -c -o "$exe" .
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
  run_phase "$phase" "$out/raw/$phase.log" env TMPDIR="$out/stores" "$exe" -test.count=1 -test.v -test.run "$tests"
 done
 exe="$out/tmp/owner-focus.test"
 export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
 run_phase authority-focus "$out/raw/authority-focus.log" env TMPDIR="$out/stores" ZEROS3_G1_RETIRE_ALL=1 "$exe" -test.count=1 -test.v -test.run '^Test(DF22RemoteOffloadReadRecallCollect|DF119RemoteProofFaults)$'

)
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "../tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "../tmp/build-$a" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-remote-raw-contiguous-carry.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-remote-raw-contiguous-carry.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-remote-raw-contiguous-carry.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-remote-raw-contiguous-carry.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-remote-raw-contiguous-carry.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit

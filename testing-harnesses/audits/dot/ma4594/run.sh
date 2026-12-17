#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df119120/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4594/run.exit || exit 0
test "$(cat ma4562/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-registry-capacity-guard.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4594/{stock,src,raw,tmp}
python3 ma4594/generate.py "$base" "$tooltmp/unstamped.go"
cd ma4594/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
cp ../check.go check_test.go
gofmt -w check_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go check_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4594RegistryRefusalBeforeIntent$' zeros3.go check_test.go
done
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
out="$root/ma4594"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go);$(sha256sum "$root/owner-df119120/manifest.json")"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="owner-$p"
  run_phase "$phase" "$out/raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^Test(DF38(RegistryValidation|OverlappingRootsRelease|CreateCrashTable|ReleaseAndInitCrashes|TakeoverCrashes)|DF119RemoteProofFaults)' .
 done
)
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "../tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "../tmp/build-$a" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-registry-capacity-guard.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-registry-capacity-guard.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-registry-capacity-guard.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-registry-capacity-guard.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-registry-capacity-guard.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit

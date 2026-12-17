#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df119120/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4662/run.exit || exit 0
test "$(cat ma4562/run.exit)" = 0
for n in 4650 4652;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-complete-proof-memory.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4662/{stock,src,raw,tmp}
python3 ma4612/prepare.py "$base" "$tooltmp/ring-variant.go"
python3 ma4652/generate.py "$base" "$tooltmp/bundles-only.go" "$tooltmp/ring-variant.go" ma4612/ring.go
python3 ma4662/generate.py "$tooltmp/bundles-only.go" "$tooltmp/unstamped.go"
cd ma4662/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
cp "$root/ma4652/check.go" "$matrix/zeros3_ma4652_test.go"
cp "$root/ma4650/check.go" "$matrix/zeros3_ma4652_retry_test.go"
out="$root/ma4662"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4652_test.go zeros3_ma4652_retry_test.go);$(sha256sum "$root/owner-df119120/manifest.json")"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="owner-$p"
  run_phase "$phase" "$out/raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^Test(MA4650IndividualAndBundleRetry|MA4652SignedWrappedBundle|DF119|DF38(ManagedBackupSurvivesCollect|CreateCrashTable))' .
 done
)
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "../tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "../tmp/build-$a" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-complete-proof-memory.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-complete-proof-memory.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-complete-proof-memory.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-complete-proof-memory.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-complete-proof-memory.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit

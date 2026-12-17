#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df121122/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 3b2c46962e26fab7be202164469df936a8bc9c11
test ! -f ma4700/run.exit || exit 0
python3 run-tools/inspect-checked-phases.py --owner owner-df121122 --require-run-pin --require native ma4690 >/dev/null
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-completion-wire.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4700/{stock,src,raw,tmp}
python3 ma4700/generate.py "$base" "$tooltmp/unstamped.go"
cd ma4700/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
cp "$root/ma4700/check.go" "$matrix/zeros3_ma4700_test.go"
out="$root/ma4700"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4700_test.go);$(sha256sum "$root/owner-df121122/manifest.json")"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="owner-$p"
  run_phase "$phase" "$out/raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^Test(MA4700SignedWideCompletion|DF121)' .
 done
)
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "../tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "../tmp/build-$a" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-completion-wire.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-completion-wire.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-completion-wire.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-completion-wire.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-completion-wire.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit

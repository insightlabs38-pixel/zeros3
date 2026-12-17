#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma4842/run.exit || exit 0
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4836 >/dev/null
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4828 >/dev/null
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .12 >&2
if (( $(df -m . | awk 'NR==2{print $4}') < 600 )); then
 opts=()
 if [[ ! -e ma4842/raw/focus-binary.log.focus-binary.sha256 ]] &&
    ! compgen -G 'ma4842/raw/focus-binary.log.focus-binary.attempt.*' >/dev/null; then
     opts=(--large-first)
 fi
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 900000000 --age-hours 0 "${opts[@]}" >&2
fi
. ./run-tools/native-build-room.sh
native_build_room 760
. ./run-tools/run_phase.sh
export GOROOT="$d/toolchain/go" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-verified-show-h2-holdout.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4842/{stock,src,raw,tmp}
python3 ma4842/generate.py "$base" "$tooltmp/unstamped.go"
cd ma4842/src;gofmt -w "$tooltmp/unstamped.go"
cp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
cp "$root/ma4842/check.go" "$matrix/zeros3_ma4842_test.go"
out="$root/ma4842"
. "$root/run-tools/select-test-output.sh"
mkdir -p "$out/stores"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA4842_FS="$out/stores"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4842_test.go);$(sha256sum "$root/owner-df123124/manifest.json")"
 tests='^TestMA4842' 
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
)
printf '0\n' >../run.exit

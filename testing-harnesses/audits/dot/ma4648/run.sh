#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df119120/upstream";base="$pin/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4648/run.exit || exit 0
test "$(cat ma4628/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=on GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-repeat-ext4.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
out="$root/ma4648";mkdir -p "$out/raw" "$out/bins"
export MA4604_STORES="$out/stores";mkdir -p "$MA4604_STORES"
findmnt -no FSTYPE -T "$MA4604_STORES" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
python3 "$root/ma4628/fingerprint-corpus.py" "$(go env GOROOT)" >"$out/raw/corpus-fingerprint.json"
cmp "$root/ma4628/corpus-fingerprint.json" "$out/raw/corpus-fingerprint.json"
for arm in stock scratch;do (
 dir="$tmp/$arm";mkdir -p "$dir"
 for f in "$pin"/*;do
  case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$dir/${f##*/}";; esac
 done
 if [[ "$arm" == scratch ]];then
  patch --batch -o "$dir/zeros3.go" "$base" "$root/ma4564/candidate-backup-scratch.patch"
  test "$(git hash-object "$dir/zeros3.go")" = "$(cat "$root/ma4564/raw/engine.blob")"
 else cp "$base" "$dir/zeros3.go";fi
 python3 "$root/ma4604/prepare.py" "$root/ma4578/check.go" "$dir/old.input"
 python3 "$root/ma4628/prepare.py" "$dir/old.input" "$dir/mount.input"
 python3 "$out/prepare.py" "$dir/mount.input" "$dir/zeros3_ma4648_test.go"
 cd "$dir";gofmt -w zeros3_ma4648_test.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4648_test.go);$(sha256sum "$root/owner-df119120/manifest.json");$(sha256sum "$out/raw/corpus-fingerprint.json")"
 phase="build-$arm"
 run_executable_phase "$phase" "$out/raw/$phase.log" "$out/bins/$arm" go test -trimpath -c -o "$out/bins/$arm" .
);done
# -trimpath deliberately omits the build-time GOROOT. Bind the validated
# public source corpus only when running the prebuilt test executables.
export GOROOT="$(go env GOROOT)"
test -d "$GOROOT/src"
run=0
for arm in stock scratch scratch stock scratch stock stock scratch;do
 run=$((run+1))
 phase="$arm-$run-focus"
 execfile="$out/bins/$arm"
 export AUDIT_INPUT_KEY="$(sha256sum "$execfile" "$out/raw/corpus-fingerprint.json");ext4;gomaxprocs=2"
 run_phase "$phase" "$out/raw/$phase.log" "$execfile" -test.v -test.count=1 -test.run '^TestMA4648Ext4BackupHoldout$'
done
printf '0\n' >"$out/run.exit"

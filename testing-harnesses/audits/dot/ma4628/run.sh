#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df119120/upstream";base="$pin/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4628/run.exit || exit 0
test "$(cat ma4564/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .33 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=on GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-packed-backup.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
out="$root/ma4628";mkdir -p "$out/raw"
export MA4604_STORES="$out/stores"
mkdir -p "$MA4604_STORES"
findmnt -no FSTYPE -T "$MA4604_STORES" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"

for arm in stock scratch;do (
 dir="$tmp/$arm";mkdir -p "$dir"
 for f in "$pin"/*;do
  case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$dir/${f##*/}";; esac
 done
 if [[ "$arm" == scratch ]];then
  patch --batch -o "$dir/zeros3.go" "$base" "$root/ma4564/candidate-backup-scratch.patch"
  test "$(git hash-object "$dir/zeros3.go")" = "$(cat "$root/ma4564/raw/engine.blob")"
 else
  cp "$base" "$dir/zeros3.go"
 fi
 python3 "$root/ma4604/prepare.py" "$root/ma4578/check.go" "$dir/mount-reference.input"
 python3 "$out/prepare.py" "$dir/mount-reference.input" "$dir/zeros3_ma4604_test.go";cd "$dir"
 gofmt -w zeros3_ma4604_test.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4604_test.go);$(sha256sum "$root/owner-df119120/manifest.json")"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="$arm-$p"
  run_phase "$phase" "$out/raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^TestMA4628Ext4BackupHoldout$' .
 done
);done
printf '0\n' >"$out/run.exit"

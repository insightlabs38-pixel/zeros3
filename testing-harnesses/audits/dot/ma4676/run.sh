#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df119120/upstream"
test "$(git hash-object "$pin/zeros3.go")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4676/run.exit || exit 0
test "$(cat ma4664/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .33 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=on GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-remote-hash-holdout.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
out="$root/ma4676";mkdir -p "$out/raw" "$tmp/src"
for f in "$pin"/*;do
 name="${f##*/}"
 if [[ "$name" == zeros3.go ]];then
  # The production source embeds itself: Go rejects a symlink as an embed file.
  cp -- "$f" "$tmp/src/$name"
 else
  ln -s -- "$f" "$tmp/src/$name"
 fi
done
test "$(git hash-object "$tmp/src/zeros3.go")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
cp "$out/check.go" "$tmp/src/zeros3_ma4676_test.go"
export MA4664_FS="$out/stores";mkdir -p "$MA4664_FS"
findmnt -no FSTYPE -T "$MA4664_FS" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
cd "$tmp/src"
gofmt -w zeros3_ma4676_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4676_test.go);$(sha256sum "$root/owner-df119120/manifest.json")"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "$out/raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4676Ext4CoalesceBeforeOffload$' .
done
printf '0\n' >"$out/run.exit"

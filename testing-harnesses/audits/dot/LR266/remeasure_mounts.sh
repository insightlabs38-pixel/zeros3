#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/lr266"
exec 9>"$d/.small-native-compiler.lock"; flock 9
(cd "$o/raw"; sha256sum -c binary.sha256)
mkdir -p "$o/raw/ext4-receipt" "$o/owned-ext4-temp"
if test "$(stat -f -c %T "$o/owned-ext4-temp")" != ext2/ext3; then
  echo "expected current workspace ext4; report rather than assuming physical I/O" >&2; exit 79
fi
df -Th /tmp "$o/owned-ext4-temp" > "$o/raw/mounts.txt"
cd "$o/native"
TMPDIR="$o/owned-ext4-temp" MA492_DATA="$d/ma492/data" GOMAXPROCS=1 "$o/raw/native.test" -test.run '^TestLR266NativePackResidency$' -test.v -test.count=1 >"$o/raw/ext4-receipt/exact.log" 2>&1
python3 "$o/code/summarize.py" "$o/raw/ext4-receipt/exact.log" >"$o/raw/ext4-receipt/summary.tsv"

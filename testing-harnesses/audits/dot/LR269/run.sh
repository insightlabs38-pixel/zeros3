#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/lr269"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test "$(stat -f -c %T "$o/raw")" = ext2/ext3
grep -q $'\tyes\t' "$d/lr266/raw/ext4-receipt/summary.tsv"
python3 "$o/code/read_ahead_probe.py" "$o/raw" > "$o/raw/panel.tsv" 2>"$o/raw/seed.sha256"

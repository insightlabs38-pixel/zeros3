#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr271"
exec 9>"$d/.small-native-compiler.lock";flock 9
# Only subprocess affinity is changed. There is no scheduler setting change.
command -v taskset >/dev/null
python3 "$o/code/affinity_panel.py" "$d" > "$o/raw/summary.tsv" 2> "$o/raw/environment.tsv"

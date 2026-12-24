#!/bin/bash
# run.sh TREE BIN         builds the lab of an engine tree into BIN
# run.sh -r OUT ROUNDS NET SHAPES CUT ARM=BIN...   interleaved rounds; NET is rtt_ms:mbit; DF167_TPL holds the prepared stores, DF167_TEST another lab
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
if [ "$1" != -r ]; then
  cp "$here/zeros3_df167lab_test.go.txt" "$1/zeros3_df167lab_test.go"
  (cd "$1" && go test -c -tags df167lab -o "$2" .); exit
fi
out=$2 rounds=$3 net=$4 shapes=$5 cut=$6; shift 6
arms=("$@")
for r in $(seq "$rounds"); do
  [ $((r % 2)) = 1 ] && order=("${arms[@]}") || order=($(printf '%s\n' "${arms[@]}" | tac))
  for a in "${order[@]}"; do
    DF167_ARM=${a%%=*} DF167_ROUND=$r DF167_NET=$net DF167_SHAPES=$shapes DF167_CUT=$cut "${a#*=}" -test.run "^${DF167_TEST:-TestDF167LabMove}\$" -test.timeout 20m > "$out.log" 2>&1 || { tail -20 "$out.log"; exit 1; }
    grep '^{' "$out.log" >> "$out"
  done
done

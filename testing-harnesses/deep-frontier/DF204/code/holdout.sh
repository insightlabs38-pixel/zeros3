#!/bin/bash
# holdout.sh PIN_TEST CAND_TEST TREES IMAGES OUT: three timed rounds, order rotated, then one round per arm with an observer.
set -e
export LAB_DIR=$(mktemp -d) LAB_TREES=$3 LAB_IMAGES=$4
run() { LAB_ARM=$2 LAB_ROUND=$3 LAB_WATCH=$4 "$1" -test.run '^TestLab204Apps$' 2>&1 | grep -E '^(LAB|COMMIT|FAIL|---|panic)' | sed "s/^/$5 $3 /" >> "$OUT"; }
OUT=$5; : > "$OUT"
arms=("$1 separate pin" "$2 separate candidate" "$2 prepared candidate-prepared")
for r in 0 1 2; do for i in 0 1 2; do set -- ${arms[$(((r + i) % 3))]}; run "$1" "$2" "$r" "" "$3"; done; done
for i in 1 2; do set -- ${arms[$i]}; run "$1" "$2" watch 1 "$3"; done
rm -r "$LAB_DIR"

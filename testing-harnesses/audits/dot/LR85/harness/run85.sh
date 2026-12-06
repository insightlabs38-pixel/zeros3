#!/usr/bin/env bash
# Usage: run85.sh FIXED_TEST_BINARY SQLITE_SOURCE GO_BINARY
set -euo pipefail
bin=$1 sqlite=$2 go=$3
export GOMAXPROCS=2
for corpus in sqlite go; do
 if [[ $corpus == sqlite ]]; then asset=$sqlite; k=5; shapes='steady burst sparse idle'; else asset=$go; k=4; shapes='steady burst'; fi
 for i in $(seq 1 "$k"); do
  if ((i%2==0)); then order='fgonly pressure16 fixed16 off existing'; else order='existing off fixed16 pressure16 fgonly'; fi
  for shape in $shapes; do
   for mode in $order; do
    if [[ $shape == idle && $mode == fgonly ]]; then continue; fi
    printf 'PAIR85 %s %s %s %s\n' "$corpus" "$i" "$shape" "$mode"
    ZS_LR85_ASSET=$asset ZS_LR85_POLICY=$mode ZS_LR85_SHAPE=$shape "$bin" -test.run '^TestLR85Foreground$' -test.timeout=25s
   done
  done
 done
done

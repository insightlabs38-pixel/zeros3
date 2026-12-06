#!/usr/bin/env bash
# Usage: run-hold85.sh HOLD_TEST_BIN SQLITE_SOURCE GO_BINARY
set -euo pipefail
bin=$1 sqlite=$2 go=$3
export GOMAXPROCS=2
for corpus in sqlite go; do
 if [[ $corpus == sqlite ]]; then asset=$sqlite; shapes='steady burst idle'; k=5; else asset=$go; shapes='burst'; k=5; fi
 for i in $(seq 1 "$k"); do
  if ((i%2==0)); then order='worker1 fixed16 fixed32 hold16 existing'; else order='existing hold16 fixed32 fixed16 worker1'; fi
  for shape in $shapes; do
   for mode in $order; do
    printf 'PAIR85 %s %s %s %s\n' "$corpus" "$i" "$shape" "$mode"
    ZS_LR85_ASSET=$asset ZS_LR85_POLICY=$mode ZS_LR85_SHAPE=$shape "$bin" -test.run '^TestLR85Foreground$' -test.timeout=25s
   done
  done
 done
done

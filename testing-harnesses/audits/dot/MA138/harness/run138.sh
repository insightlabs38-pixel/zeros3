#!/usr/bin/env bash
# Usage: run138.sh /absolute/path/to/confirm.test /path/to/asset
# Build confirm.test using the base package and the three comparison tests.
set -euo pipefail
bin=$1 asset=$2
export GOMAXPROCS=2
for pair in 1 2 3 4 5 6 7 8; do
  if ((pair%2==0)); then modes='lease32 lease16 32 16 112 legacy'; else modes='legacy 112 16 32 lease16 lease32'; fi
  for sync in 0 1; do
    for mode in $modes; do
      ZS_MA138_CREDITS=$mode ZS_MA138_SYNC=$sync "$bin" -test.run '^TestMA138ResidentMatrix$' -test.timeout 35s
    done
  done
done
for pair in 1 2 3 4 5 6 7 8; do
  if ((pair%2==0)); then modes='lease credit legacy'; else modes='legacy credit lease'; fi
  for shape in one many alternating; do
    for mode in $modes; do
      ZS_MA138_ALL_WRITERS=$mode ZS_MA138_HELDOUT=$shape ZS_MA138_ASSET=$asset "$bin" -test.run '^TestMA138Heldout$' -test.timeout 35s
    done
  done
done

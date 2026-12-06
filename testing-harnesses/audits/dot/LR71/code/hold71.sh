#!/usr/bin/env bash
# Unsupported or failed official binaries remain visible in the ledger.
set -euo pipefail
p=$1
mkdir -p "$p/new-methods"
printf 'file\tadmission\ttrail\n' > "$p/logs/holdout-state.tsv"
for f in "$p"/inputs/*.dll; do
    n=$(basename "$f")
    scratch="$p/one-$n"
    log="$p/logs/hold-$n.log"
    if MA116_INPUTS="$f" LR71_METHODS="$scratch" GOMAXPROCS=1 GOGC=80 taskset -c 7 "$p/trace71.test" -test.run '^TestLR71Capture$' -test.v > "$log" 2>&1; then
        mv "$scratch/$n.gob" "$p/new-methods/$n.gob"
        rmdir "$scratch"
        printf '%s\texact\t%s\n' "$n" "$(grep '^--- PASS:' "$log")" >> "$p/logs/holdout-state.tsv"
    else
        printf '%s\tnot admitted\t%s\n' "$n" "$(sed -n '2p' "$log" | cut -c1-200)" >> "$p/logs/holdout-state.tsv"
        rmdir "$scratch" 2>/dev/null || :
    fi
done

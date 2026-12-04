#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p limits profiles
# This is post-holdout client-only attribution. The subprocess fixtures
# explicitly keep their own memory limits off. No process-wide defaults
# outside these local test commands are changed.
for limit in 48MiB 96MiB; do
  for fam in go-1 kube-1 python-1;do
    for rep in 0 1;do
      if ((rep));then arms='selected-small selected stock-small stock';else arms='stock stock-small selected selected-small';fi
      for a in $arms;do
        LR13_FAMILY="$fam" LR13_TOPO=split LR13_LANE=primary GOMAXPROCS=2 GOGC=100 GOMEMLIMIT="$limit" \
          ./"$a.test" -test.v -test.run '^TestLR13Cell$' -test.timeout=90s >"limits/$limit.$fam.$rep.$a.log"
      done
    done
  done
done
python3 limits.py >limits.tsv
bash profiles.sh "$go"

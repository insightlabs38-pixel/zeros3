#!/usr/bin/env bash
set -euo pipefail
mkdir -p confirm
for lim in off 96MiB;do
    for fam in go-2 kube-2 python-2;do
        for rep in 0 1 2 3 4;do
            if ((rep%2));then arms='selected-small selected';else arms='selected selected-small';fi
            for a in $arms;do
                LR13_FAMILY="$fam" LR13_TOPO=split LR13_LANE=primary GOMAXPROCS=2 GOGC=100 GOMEMLIMIT="$lim" \
                   ./"$a.test" -test.v -test.run '^TestLR13Cell$' -test.timeout=90s >"confirm/$lim.$fam.$rep.$a.log"
            done
        done
    done
done
python3 confirm.py >confirm.tsv

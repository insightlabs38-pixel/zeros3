#!/bin/sh
# F19 frozen holdout (HOLDOUT.md): whole-store lanes with time series, then the per-family cost map.
C=/home/user/wt/audit/testing-harnesses/audits/F19/code
export T=/home/user/bin/zeros3-f19b.test TRACE=/home/user/corpus/trace-holdout.tsv SPLIT=holdout TAG=holdout
R=/home/user/run/ho LANES="cdc ardg ardstarg epoch" $C/run_dev.sh
R=/home/user/run/hofam GROUPS_="ng-mjs pdfw-js e2c-json swc-node npmB ctl" LANES="cdc ardg ardstarg epoch" $C/run_fam.sh
echo "$(date -u +%T) holdout done"

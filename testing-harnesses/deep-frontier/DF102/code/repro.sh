#!/bin/bash
# DF102 reproduction. Usage: code/repro.sh WORKDIR. Copies the lab harness into the repo root
# (build tags df102lab / df102xb), builds stores and runs every panel; JSON lines on stdout.
set -eu
W=${1:?workdir}; R=$(git rev-parse --show-toplevel); C=$R/testing-harnesses/deep-frontier/DF102/code
mkdir -p $W/bin $W/st $W/cold $W/coldst $W/prof
for f in zeros3_df102lab_test.go zeros3_df102enc_lab_test.go zeros3_df102cold_lab_test.go zeros3_df102xb_lab_test.go; do cp $C/$f.txt $R/$f; done
cd $R && go test -tags df102lab -c -o $W/bin/lab.test . && go test -c -o $W/bin/cand.test .
# 1. Hot stores (DF72/DF83 workloads), default pass + CPU profiles.
ZEROS3_DF83_PASS=src,json,logs,big,bin,mixed,rep,rand ZEROS3_DF83_DIR=$W/st ZEROS3_DF83_PROF=$W/prof $W/bin/cand.test -test.run '^TestDF83Pass$' -test.v -test.timeout 2h
S=""; for wl in src json logs big bin mixed rep rand; do S="$S,$wl=$W/st/store-$wl"; done; S=${S#,}
P=""; for wl in src json logs mixed; do P="$P,$wl=$W/st/pass-$wl"; done; P=${P#,}
# 2. Census and the encoder frontier (records > 4 KiB): flate levels, pdEncoder, bucketed bd arms
#    (bd ways,lazy,nice,skipLog,long,blockToks,insertMax,tooFar,good,stride; bdm = branch-free candidate mask).
ZEROS3_DF102_STORES=$S $W/bin/lab.test -test.run TestDF102Census -test.v
ZEROS3_DF102_ROUNDS=5 ZEROS3_DF102_STORES=$S ZEROS3_DF102_ARMS="flate6;flate6;flate5;pd;pd8,8,64,16;bd4,32,128,8,1,16384,1073741824,0,258,1;bd2,16,64,8,1,16384,1073741824,0,258,2;bdm4,16,64,8,1,16384,1073741824,0,258,2;bd1,0,32,7,1,16384,1073741824,0,32,2" \
  $W/bin/lab.test -test.run TestDF102Enc -test.v -test.timeout 2h
# 3. D74-F block choice on small records (preset contexts as stored).
ZEROS3_DF102_STORES=$P $W/bin/lab.test -test.run TestDF102BlockChoice -test.v
# 4. Cold (LZRC) panels: build corpora as in DF102/README (gz, dictrep, rand, mixgz, mixrep, dictonly, bin, src; held-out held, heldpng, heldbin),
#    then per corpus: ZEROS3_DF102_COLD=$W/cold/<c> ZEROS3_DF102_KEEP=$W/coldst/<c> lab.test -test.run TestDF102ColdBuild
#    and ZEROS3_DF102_STORES=<c>=$W/coldst/<c>,... lab.test -test.run 'TestDF102ColdScreen(Records)?$'.
# 5. Dictionary-trial margin probe: apply code/dict-slack-probe.patch to zeros3.go (lab only) and vary nativeDictStageSlack.
# 6. Cross-build: build zeros3_df102xb_lab_test.go into the baseline tree (git archive 5e63f63e) and this tree with -tags df102xb,
#    then ZEROS3_DF102_READ=<store> <bin> -test.run TestDF102CrossRead in both directions.

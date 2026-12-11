#!/bin/bash
# DF72 reproducible A/B panel. Usage: code/panel.sh WORKDIR [stores|pass|fg|churn|cli|flake|all]
# Builds bin/base.test (baseline 08fcb4bc engine + the DF72 bench harness) and bin/cand.test
# (this tree), raw stores, then interleaved base/cand runs; JSON lines go to WORKDIR/raw/.
# Cold-cache passes need root (drop_caches).
set -u
W=${1:?workdir}; what=${2:-all}; R=$(git rev-parse --show-toplevel); mkdir -p $W/bin $W/st $W/raw $W/work
BASE=08fcb4bc81baa544ca6de6cd497847a66afe47a3
build() {
  rm -rf $W/basetree && mkdir -p $W/basetree && git -C $R archive $BASE | tar -x -C $W/basetree
  cp $R/zeros3_df72_bench_test.go $W/basetree/
  (cd $W/basetree && go test -c -o $W/bin/base.test . && go build -o $W/bin/zeros3-base zeros3.go)
  (cd $R && go test -c -o $W/bin/cand.test . && go build -o $W/bin/zeros3-cand zeros3.go)
}
dirof() { [ $1 = base ] && echo $W/basetree || echo $R; }
jl() { sed -n 's/^ *zeros3_df72_bench_test.go:[0-9]*: //p' | grep '^{' | sed "s/^{/{\"bin\":\"$1\",\"round\":$2,/"; }
[ -x $W/bin/cand.test ] || build
case $what in stores|all)
  for wl in src vers rand mixed big; do [ -d $W/st/${wl}raw ] || (cd $R && ZEROS3_DF72_BUILD=$wl ZEROS3_DF72_STORE=$W/st/${wl}raw \
    $W/bin/cand.test -test.run '^TestDF72Build$' -test.timeout 1h); done;; esac
case $what in pass|all)
  for r in 1 2; do for st in srcraw versraw randraw mixedraw bigraw; do for b in base cand; do for arm in default ref; do
    [ $b = base ] && [ $arm = ref ] && continue
    (cd $(dirof $b) && ZEROS3_DF72_STORE=$W/st/$st ZEROS3_DF72_ARM=$arm ZEROS3_DF72_WORK=$W/work \
      $W/bin/$b.test -test.run '^TestDF72Pass$' -test.v -test.timeout 1h) | jl $b $r >> $W/raw/pass.jsonl
  done; done; done; done;; esac
case $what in fg|all)
  for r in 1 2 3; do for b in base cand; do for arm in idle default ref; do
    [ $b = base ] && [ $arm = ref ] && continue
    (cd $(dirof $b) && ZEROS3_DF72_STORE=$W/st/srcraw ZEROS3_DF72_ARM=$arm ZEROS3_DF72_WORK=$W/work \
      $W/bin/$b.test -test.run '^TestDF72Foreground$' -test.v -test.timeout 1h) | jl $b $r >> $W/raw/fg.jsonl
  done; done; done;; esac
case $what in churn|all)
  for r in 1 2; do for b in base cand; do
    (cd $(dirof $b) && ZEROS3_DF72_CHURN=1 ZEROS3_DF72_EPOCHS=16 ZEROS3_DF72_ARM=default ZEROS3_DF72_WORK=$W/work \
      $W/bin/$b.test -test.run '^TestDF72Churn$' -test.v -test.timeout 1h) | jl $b $r >> $W/raw/churn.jsonl
  done; done;; esac
case $what in cli|all) S=$W $R/testing-harnesses/deep-frontier/DF72/code/clirun.sh $W/raw/cli.jsonl;; esac
case $what in flake|all) S=$W $R/testing-harnesses/deep-frontier/DF72/code/flake.sh;; esac

#!/bin/bash
# holdout.sh <set> <round> <out>: the plan of HOLDOUT.md on one set, arms interleaved phase by phase.
# One run at a time: it takes a lock.
# LAB holds pin.test and new.test (the lab test built in each tree); CORP the unpacked sets, <set>/a and <set>/b.
LAB=${LAB:-/home/user/lab}; CORP=${CORP:-/home/user/corp}; S=$1; R=$2; OUT=$3
exec 9> $LAB/lock; flock -n 9 || { echo "another run holds $LAB/lock"; exit 1; }
arms=(pin aa new); for ((i = 0; i < R % 3; i++)); do arms=("${arms[@]:1}" "${arms[0]}"); done
export LAB_A=$CORP/$S/a LAB_B=$CORP/$S/b LAB_SEED=$R; [ $S = scale ] && export LAB_SYNTH=${LAB_SYNTH:-1500000}
phase() { # name, env...
  local ph=$1; shift
  for arm in "${arms[@]}"; do
    bin=$arm; [ $arm = aa ] && bin=pin
    env LAB_PH=$ph LAB_DIR=$LAB/h-$S-$arm "$@" $LAB/$bin.test -test.run 'DF169Real$' -test.timeout 30m 2>&1 | grep -E '^real|FAIL|wrong|_test.go' | sed "s/^/$S r$R $arm /" >> $OUT
  done
}
case ${PHASES:-all} in all) P="put open cold open cold open get get reput update";; *) P=$PHASES;; esac
for ph in $P; do
  [ $ph = put ] && rm -rf $LAB/h-$S-{pin,aa,new}
  [ $ph = update ] && [ ! -d $LAB_B ] && continue
  phase $ph
done
if [ -d $LAB_B ] && [[ " $P " = *" update "* ]]; then for ph in open cold open all; do phase $ph LAB_CUR=b; done; fi

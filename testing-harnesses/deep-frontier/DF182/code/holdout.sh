#!/bin/bash
# holdout.sh DATA PIN.test CAND.test OUT [2]: three rounds, order rotated. DATA/t holds the unpacked releases of set 1, or of set 2.
D=$1/t; OUT=$4; export DF182DIR=$1/tmp DF182LAB=real; mkdir -p $DF182DIR; : > $OUT
one() { # arm binary input
  local l; case $3 in
  H1) export DF182TREES=$(for v in 10 11 12 13 14 15; do echo $D/node20.$v; done | paste -sd:) DF182DEPTH=1;;
  H2) export DF182TREES=$(for v in 5.0 5.0.1 5.0.2 5.0.3 5.0.4 5.0.5; do echo $D/django$v; done | paste -sd:) DF182DEPTH=1;;
  H3) export DF182TREES=$D/node20.10:$D/node20.15 DF182DEPTH=4 DF182MAXSCOPES=2000;;
  K1) export DF182TREES=$D/linux6.6.1:$D/linux6.6.2:$D/linux6.6.3 DF182DEPTH=1;;
  K2) export DF182TREES=$(for v in 0 1 2 3 4; do echo $D/cpython3.12.$v; done | paste -sd:) DF182DEPTH=1;; esac
  $2 -test.run '^TestDF182Lab$' -test.timeout 600s > $1.log.$$ 2>&1; l=$?
  grep '^{' $1.log.$$ | sed "s/^{/{\"arm\":\"$1\",\"in\":\"$3\",\"round\":$R,/" >> $OUT
  [ $l = 0 ] || { echo "$1 $3 round $R failed" | tee -a $OUT; grep -v '^{' $1.log.$$ | tail -5; }; rm $1.log.$$
}
for R in 1 2 3; do for I in $([ "$5" = 2 ] && echo K2 K1 || echo H2 H1 H3); do
  [ $I$R = K13 ] && continue
  case $R in 1) O="pin cand pin2";; 2) O="cand pin2 pin";; 3) O="pin2 pin cand";; esac
  for A in $O; do case $A in cand) B=$3;; *) B=$2;; esac; one $A $B $I; done
done; done; echo done

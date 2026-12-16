#!/bin/bash
# scored.sh OUTTAG FAM...: the frozen F45 comparison (FROZEN.md). Per family, serial and interleaved (the arm order
# rotates by family index), each arm builds its own store (TestF39Build: put, optimize, online maintenance until
# idle, compact, exact whole reads, verify -deep) and then reads it (TestF39Read, all classes, cold and warm).
# Arms: P0 pin default; P1 pin strong; P1b pin strong again (A/A); Z1 proto strong; P1a/M1a/Z1a the same three
# engines strong with the rewrite charge lifted (F45_MW=1e-9: the END-state ablation, labelled modelled policy).
W=${W:-/home/user/f45}; C=$W/pub/testing-harnesses/audits/F45/code
tag=$1; shift
arms=(P1 Z1 P1a Z1a M1a P0 P1b)
i=0
for fam in "$@"; do
  n=${#arms[@]}
  for k in $(seq 0 $((n-1))); do
    a=${arms[$(( (k+i) % n ))]}
    case $a in
      P0) bin=pin pol=default mw=;; P1|P1b) bin=pin pol=strong mw=;; Z1) bin=proto pol=strong mw=;;
      P1a) bin=pin pol=strong mw=1e-9;; Z1a) bin=proto pol=strong mw=1e-9;; M1a) bin=mid pol=strong mw=1e-9;;
    esac
    d=$W/stores/$tag/$fam.$a; o=$W/out/$tag; rm -rf $d; mkdir -p $d $o
    python3 $C/rtime.py env F45_MW=$mw F39_MANIFEST=$W/man/$fam.tsv F39_KEEP=$d F39_POLICY=$pol $W/bin/$bin.test \
      -test.run 'TestF39Build$' -test.v -test.timeout 3h > $o/build-$fam-$a.txt 2>&1
    rb=$?
    python3 $C/rtime.py env F39_MANIFEST=$W/man/$fam.tsv F39_KEEP=$d F39_CAP_S=${CAP_S:-90} $W/bin/$bin.test \
      -test.run 'TestF39Read$' -test.v -test.timeout 3h > $o/read-$fam-$a.txt 2>&1
    echo "$fam $a build=$rb read=$? $(date -u +%T) $(grep -E '^F39STAGE\t(optimize|online|maint)|^F39CHECK' $o/build-$fam-$a.txt | cut -f2-6 | tr '\n\t' '  ' | cut -c1-300)"
    [ "$KEEPSTORES" = 1 ] || case $a in Z1|Z1a|P1) ;; *) rm -rf $d;; esac
  done
  i=$((i+1))
done

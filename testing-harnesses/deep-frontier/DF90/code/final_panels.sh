#!/bin/bash
# Recovery A/B: pin 7359d680 (base) vs DF90 candidate (fin), rotated, twice each; A/A = the two runs of each binary.
set -u
W=/tmp/claude-0/-home-user-zeros3/b1722799-f6cc-5bce-a920-00b98551ea79/scratchpad/w; C=/home/user/wt90/testing-harnesses/deep-frontier/DF90/code
export TMPDIR=$W/tmp; cd $W/r
fail=0
run() { st=$1 seg=$2 tag=$3; for i in 1 2; do
  if [ $i = 1 ]; then order="base fin"; else order="fin base"; fi
  for b in $order; do
    if SEG=$seg LAB=$W/bin/lab.test bash $C/panel.sh $W/bin/$b $W/stores/$st F.$tag.$b.$i >/dev/null 2>F.$tag.$b.$i.err; then
      bad=$(grep -c '"rc": [1-9]' F.$tag.$b.$i.jsonl); [ "$bad" = 0 ] && echo "ok $tag $b $i" || { echo "FAIL rc $tag $b $i"; fail=1; }
    else echo "FAIL panel $tag $b $i"; fail=1; fi
  done; done; }
run go 1 go-seg; run go 0 go-fresh; run goc 1 goc-seg; run py13 1 py13-seg
echo "done fail=$fail" > $W/final_panels.done

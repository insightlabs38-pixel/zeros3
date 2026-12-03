#!/bin/bash
# qualify.sh BIN OUTDIR [parts] [jobs]: run every top-level test/fuzz seed of BIN in round-robin
# partitions (resumable: a partition with a .done file is skipped), then summarize.
BIN=$1; O=$2; P=${3:-10}; J=${4:-2}
mkdir -p $O
[ -f $O/list.txt ] || $BIN -test.list '.*' | grep -E '^(Test|Fuzz|Example)' > $O/list.txt
python3 -I - $O/list.txt $P $O <<'PY'
import sys
names=[l.strip() for l in open(sys.argv[1]) if l.strip()]
P=int(sys.argv[2])
for p in range(P):
    open(f"{sys.argv[3]}/p{p:02d}.re","w").write("^(" + "|".join(names[p::P]) + ")$")
PY
run() {
  p=$1
  [ -f $O/$p.done ] && return
  s=$(date +%s)
  (cd ${REPO:-.} && $BIN -test.run "$(cat $O/$p.re)" -test.v -test.timeout 40m > $O/$p.log 2>&1); rc=$?
  echo "$p rc=$rc secs=$(( $(date +%s)-s )) pass=$(grep -c '^--- PASS' $O/$p.log) fail=$(grep -c '^--- FAIL' $O/$p.log) skip=$(grep -c '^--- SKIP' $O/$p.log)" > $O/$p.done
}
export -f run; export O BIN
ls $O/*.re | xargs -n1 basename | sed 's/\.re$//' | xargs -P $J -I{} bash -c 'run {}'
cat $O/p*.done
awk '{for(i=1;i<=NF;i++){split($i,a,"="); s[a[1]]+=a[2]}} END{print "total: " s["pass"] " pass, " s["fail"] " fail, " s["skip"] " skip"}' $O/p*.done

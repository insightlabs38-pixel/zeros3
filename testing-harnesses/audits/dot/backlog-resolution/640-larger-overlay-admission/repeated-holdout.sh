#!/bin/bash
# Separate, serial rotated pairs after initial normal and race. Existing compiled
# exact stock and candidate only, no source changes or full suite.
set -e
P="$1"; export ZEROS3_BACKLOG_640_TS=/tmp/zs-ts528-corpus GOMAXPROCS=2 GOGC=90
for i in 0 1 2; do
 if [ $((i%2)) = 0 ]; then arms='stock candidate'; else arms='candidate stock'; fi
 for arm in $arms; do
  if [ "$arm" = stock ]; then B=/tmp/zs-volrope640-stock.test; else B=/tmp/zs-volrope640.test; fi
  "$B" -test.run '^TestBacklogVolumePendingLeaves640$' -test.v -test.timeout=10m > "$P/holdout-$i-$arm.txt" 2>&1
  grep 'native_exact bs=' "$P/holdout-$i-$arm.txt" | sed 's/^.*native_exact /native_exact /' > "$P/holdout-$i-$arm.golden"
  cmp "$P/stock-panel.golden" "$P/holdout-$i-$arm.golden"
 done
done
python - "$P" <<'PY'
import pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1])
rows={}
def ns(x):
 for unit,factor in [('ms',1e6),('µs',1e3),('ns',1),('s',1e9)]:
  if x.endswith(unit):
   return float(x[:-len(unit)])*factor
 raise ValueError(x)
for file in p.glob('holdout-*-*.txt'):
 arm=file.stem.split('-')[-1]
 for l in file.read_text().splitlines():
  m=re.search(r'native_measure bs=(\d+) pattern=(\S+) edits=(\d+) candidate=\S+ promoted=\S+ edit_wall=(\S+) commit_wall=(\S+) active_alloc=(\d+) active_allocs=(\d+)',l)
  if m:
   bs,pattern,edits,e,c,a,n=m.groups()
   rows.setdefault((int(bs),pattern,int(edits),arm),[]).append((ns(e),ns(c),ns(e)+ns(c),int(a),int(n)))
for key,v in sorted(rows.items()):
 assert len(v)==3
 print(key,'medians edit_ms commit_ms sum_ms allocated_B mallocs',*[round(statistics.median(x[i] for x in v)/(1e6 if i<3 else 1),4) for i in range(5)])
PY

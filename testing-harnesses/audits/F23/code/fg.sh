#!/usr/bin/env bash
# fg.sh REGIME RTT UP DOWN: foreground read lanes against the store under test
# served by `zeros3 serve` (remote through the proxy), each lane on a fresh
# copy of the offloaded snapshot with an empty persistent page cache unless
# the lane says warm. Receipts: $W/fg/<regime>-<lane>.{ops.jsonl,sum,trace,rss}
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f23lib.sh"
R=$1; RTT=$2; UP=$3; DN=$4; SET=${SET:-/home/user/f23w/sets/dev}; LANES=${LANES:-whole warm sparse clustered range1m conc8 mixed}
O=$W/fg; mkdir -p $O
fresh() { stopp local; stopp backend; rm -rf "$W/store" "$W/backend" && cp -a "$W/store.offloaded" "$W/store" && cp -a "$W/backend.offloaded" "$W/backend"; start_backend; start_local; }
lane() { local l=$1; shift; setnet "$R-$l" $RTT $UP $DN ${JIT:-0}; rm -f $O/$R-$l.ops.jsonl
  lg "$@" -manifest $SET/manifest.jsonl -bucket b -lane $R-$l -out $O/$R-$l.ops.jsonl; echo "rc=$?" >$O/$R-$l.rc
  grep VmHWM /proc/$(cat $W/local.pid)/status >$O/$R-$l.rss; sleep 1.2
  python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$R-$l" >$O/$R-$l.trace; python3 -I "$HERE/lgsum.py" $O/$R-$l.ops.jsonl >$O/$R-$l.sum
  echo "== $R $l $(cat $O/$R-$l.rc) $(cat $O/$R-$l.rss)"; cat $O/$R-$l.sum; cut -c1-220 $O/$R-$l.trace; }
for l in $LANES; do case $l in
  whole) fresh; lane whole read -mode whole -conc 1 ;;
  warm) stopp local; start_local; lane warm read -mode whole -conc 1 ;;   # after whole: restart, disk cache warm
  sparse) fresh; lane sparse read -mode sparse -len 4096 -count 100 -conc 1 -seed 11 ;;
  clustered) fresh; lane clustered read -mode clustered -len 4096 -count 12 -conc 1 -seed 12 ;;
  range1m) fresh; lane range1m read -mode range -len 1048576 -count 48 -conc 4 -seed 13 ;;
  conc8) fresh; lane conc8 read -mode sparse -len 4096 -count 200 -conc 8 -seed 14 ;;
  mixed) fresh; lane mixed mixed -mode sparse -len 4096 -conc 1 -count 1000 -bg 2 -dur ${MIXDUR:-40s} -gap 200ms -seed 15 ;;
  # working set larger than the caches: 4 MiB page cache, no disk cache, so
  # background whole readers and sparse readers both keep reaching the remote
  sparsesmall) fresh; stopp local; ZEROS3_REMOTE_CACHE_MIB=4 ZEROS3_REMOTE_DISK_CACHE_MIB=0 start_local
     lane sparsesmall read -mode sparse -len 4096 -count 150 -conc 1 -gap 200ms -seed 15 ;;
  mixsmall) fresh; stopp local; ZEROS3_REMOTE_CACHE_MIB=4 ZEROS3_REMOTE_DISK_CACHE_MIB=0 start_local
     lane mixsmall mixed -mode sparse -len 4096 -conc 1 -count 1000 -bg ${BG:-2} -dur ${MIXDUR:-40s} -gap 200ms -seed 15 ;;
esac; done
stopp local

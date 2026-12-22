#!/bin/bash
# settle.sh STORE...: copies, collects and rewrites everything; allocated bytes without the plan cache
S=/tmp/claude-0/-home-user-zeros3/917c5a9c-b236-53c4-9815-bc988c4b9009/scratchpad
for d in "$@"; do ( n=$(basename $d); t=$S/tmp/settle-$n; rm -rf $t; cp -r $d $t; z=$S/z-new; case $n in base*|hub*) z=$S/z-base;; esac
 { $z gc -store $t -apply; $z compact -store $t -apply; $z repack -store $t -apply -recompress -max-live-percent 100; $z gc -store $t -apply; } > $S/tmp/settle-$n.log 2>&1 || echo "$n FAILED $(tail -1 $S/tmp/settle-$n.log)"
 a=$(find $t -path $t/plan-cache -prune -o -type f -printf '%b\n' | awk '{s+=$1} END {print int(s/2)}'); p=$(du -skc $t/packs | tail -1 | cut -f1); echo "$n settled $a KB in files (packs $p)"; rm -rf $t ) & done; wait

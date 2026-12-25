#!/bin/bash
W="$1"; export GOGC=90 GOMAXPROCS=2 ZEROS3_BACKLOG_251_ROOT="$W"
for rep in 0 1 2 3 4; do
 if [ $((rep%2)) = 0 ]; then arms='stock candidate'; else arms='candidate stock'; fi
 for a in $arms; do
  if [ "$a" = stock ];then d=/tmp/zs-window548-stock; b=/tmp/zs-window548-stock.test;else d=/tmp/zs-window554-native;b=/tmp/zs-window554.test;fi
  printf 'rep=%s arm=%s\n' "$rep" "$a"
  (cd "$d"; "$b" -test.run '^TestBacklogWindow548Golden$/^DEX$' -test.v -test.timeout=5m) || exit $?
 done
done

#!/bin/bash
set -u
W="$1"; G="$2"; export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
# Never race with unit330's compiler/panel.
while [ ! -f "$W/trial330-study/panel.exit" ]; do
  if [ "$(cat "$W/trial330-study/build.exit")" = 1 ] && [ "$(stat -c %Y "$W/trial330-study/build.exit")" -gt "$(stat -c %Y "$W/trial330-study/zeros3_backlog_trial330_test.go")" ]; then break; fi
  sleep 4
done
for a in stock candidate; do
  d="$W/copy331-$a"
  if [ "$a" = stock ]; then cd /tmp/zs-copy331-stock-retire; else cd /tmp/zs-copy331-native; fi
  "$G" test -c -o /tmp/zs-copy331-"$a"-retire.test *.go >"$d/retired-build.txt" 2>&1; rc=$?; echo "$rc" >"$d/retired-build.exit"
  if [ "$rc" = 0 ]; then
    GOGC=90 ZEROS3_BACKLOG_COPY331_RETIRED=1 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-copy331-"$a"-retire.test -test.run '^TestBacklogCopy331Native$' -test.v >"$d/retired-panel.txt" 2>&1
    echo $? >"$d/retired-panel.exit"
  fi
done
cd /tmp/zs-copy331-native
d="$W/copy331-candidate"
GOGC=90 /tmp/zs-copy331-candidate.test -test.run '^TestDF45ProducerIdentity$' -test.v >"$d/identity-panel.txt" 2>&1; echo $? >"$d/identity-panel.exit"
"$G" test -race -c -o /tmp/zs-copy331-race.test *.go >"$d/race-build.txt" 2>&1; rc=$?; echo "$rc" >"$d/race-build.exit"
if [ "$rc" = 0 ]; then
  GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-copy331-race.test -test.run '^TestBacklogCopy331Model$|^TestDF95ReadModelExact$' -test.v >"$d/race-panel.txt" 2>&1; echo $? >"$d/race-panel.exit"
fi

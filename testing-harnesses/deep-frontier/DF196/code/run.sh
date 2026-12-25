#!/bin/bash
# run.sh LAB PIN NEW DATA OUT ROUNDS: the arms of HOLDOUT.md, interleaved; one JSON line per step and arm in OUT
here=$(dirname $(readlink -f $0)); lab=$1 pin=$2 new=$3 data=$4 out=$5; : >$out
one() { # label binary arm
  local st=$(mktemp -d /tmp/w/run.XXXX)
  local p=$($here/srv.sh $2 $st/s 9711)
  $lab http://127.0.0.1:9711 $p $st/s $3 $data 2>/dev/null | sed "s/^{/{\"label\":\"$1\",\"round\":$r,/" >>$out
  kill $p; while kill -0 $p 2>/dev/null; do sleep .02; done
  for s in gc repack gc; do $2 $s -store $st/s -apply >/dev/null 2>&1; done
  local t0=$(date +%s%N); p=$($here/srv.sh $2 $st/s 9711); local t1=$(date +%s%N)
  kill $p; while kill -0 $p 2>/dev/null; do sleep .02; done
  echo "{\"label\":\"$1\",\"round\":$r,\"step\":\"settled\",\"allocated\":$(du -sB1 $st/s | cut -f1),\"journal\":$(du -sB1 $st/s/journal | cut -f1),\"start_ms\":$(((t1-t0)/1000000))}" >>$out
  rm -rf $st
}
for r in $(seq $6); do
  one keys-pin $pin keys; one versions-new $new versions; one plain-pin $pin plain; one plain-new $new plain; one plain-pin2 $pin plain
done

#!/bin/bash
# Sequential focused checks (one at a time on the shared 4 vCPU): FB08 under -race at two revisions, the DF22
# resumed-run name count, a shuffled single-process run of the <=1 s tests, and FuzzXDeltaEnvelope seeds.
set -u
SP=$1; OUT=$SP/checks2; mkdir -p $OUT; cd /home/user/zeros3
git worktree add --detach /home/user/w_d0f476c d0f476c >/dev/null 2>&1
git worktree add --detach /home/user/w_a4fdabf a4fdabf >/dev/null 2>&1
ts() { date -u +%FT%TZ; }
for w in /home/user/src:e8e86c5 /home/user/w_d0f476c:d0f476c; do d=${w%%:*}; r=${w##*:}
  echo "$(ts) race FB08 at $r" >> $OUT/progress
  ( cd $d && timeout 1500 go test -race -count=1 -run '^TestFB08NativeWireSelection$' -v . > $OUT/fb08_race_$r.log 2>&1; echo "exit $?" >> $OUT/fb08_race_$r.log )
  ( cd $d && timeout 600 go test -count=1 -run '^TestFB08NativeWireSelection$' -v . > $OUT/fb08_norace_$r.log 2>&1; echo "exit $?" >> $OUT/fb08_norace_$r.log )
done
echo "$(ts) list a4fdabf" >> $OUT/progress
( cd /home/user/w_a4fdabf && go test -count=1 -list '.*' . > $OUT/list_a4fdabf.txt 2>&1; echo "exit $?" >> $OUT/list_a4fdabf.txt )
echo "$(ts) shuffle" >> $OUT/progress
RE="^($(paste -sd'|' $SP/run/le1s.txt))\$"
B=$(ls $SP/vlog/t1/bin/normal-*.test | head -1)
( cd /home/user/src && TMPDIR=$(mktemp -d $SP/shufXXXX) timeout 2400 $B -test.run "$RE" -test.shuffle 20261203 -test.count=1 -test.timeout 40m > $OUT/shuffle.log 2>&1; echo "exit $?" >> $OUT/shuffle.log )
for v in base:/home/user/src patched:/home/user/pb; do n=${v%%:*}; d=${v##*:}
  echo "$(ts) fuzz $n" >> $OUT/progress
  ( cd $d && timeout 900 go test -run '^$' -fuzz '^FuzzXDeltaEnvelope$' -fuzztime 30s -parallel 4 -test.fuzzcachedir=$(mktemp -d $SP/fzXXXX) . > $OUT/fuzz_$n.log 2>&1; echo "exit $?" >> $OUT/fuzz_$n.log )
  ( cd $d && timeout 900 go test -count=1 -run '^FuzzXDeltaEnvelope$' -coverprofile=$OUT/cover_$n.out . > $OUT/cover_$n.log 2>&1; go tool cover -func=$OUT/cover_$n.out 2>/dev/null | grep -E 'xdParseHeader|xdDecodeFrame|xdDecodeResid|Resid' > $OUT/cover_$n.func )
done
echo "$(ts) done" >> $OUT/progress

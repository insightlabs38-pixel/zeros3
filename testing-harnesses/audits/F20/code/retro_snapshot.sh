#!/bin/sh
# F20 X1: the snapshot store every release plans. Written by the oldest release (DF24 0b01148e) through the F20
# applier compiled into DF24's own test package, so every later release opens a store format it must read:
# dev trace epochs 0..13 (all arrivals, no deletes or prunes), no optimize.
set -e
F=/home/user/f20; W=/home/user/wt/retro-tst; B=$F/bin-retro; mkdir -p $B
[ -d $W ] || git -C /home/user/zeros3 worktree add -q --detach $W 0b01148e
cp $F/code/zeros3_f20_apply_test.go $W/
[ -x $B/f20apply-df24.test ] || (cd $W && nice -n 10 go test -c -tags f20 -o $B/f20apply-df24.test .)
rm -f $W/zeros3_f20_apply_test.go
S=$F/run/retro-snap; rm -rf $S
for e in 0 1 2 3 4 5 6 7 8 9 10 11 12 13; do
  F20_TRACE=$F/corpus/trace-dev.tsv F20_CORPUS=$F/corpus F20_SPLIT=dev F20_STORE=$S F20_EPOCH=$e \
    $B/f20apply-df24.test -test.run '^TestF20Apply$' -test.count=1 > /dev/null
done
du -sh $S

#!/bin/bash
# Coverage-guided legs: go test -fuzz in a scratch worktree per leg (engine and seed file chosen per leg),
# no on-disk corpus (testdata/fuzz/FuzzXDeltaEnvelope removed), own fuzz cache per leg.
S=/tmp/claude-0/s/109497720961/scratchpad/q1; F=$S/fuzz; O=$F/run4; R=/home/user/zeros3
OLDSEEDS=$F/old_authority_test.go; git -C $R show c8645c2^:zeros3_authority_test.go > $OLDSEEDS
mut() { python3 -c "
p='zeros3.go';s=open(p).read();a='\t\t\tif off > uint64(h.bases[bi].Size) || ln > uint64(h.bases[bi].Size)-off {';assert s.count(a)==1;open(p,'w').write(s.replace(a,'\t\t\tif tag != 3 && (off > uint64(h.bases[bi].Size) || ln > uint64(h.bases[bi].Size)-off) {',1))"; }
leg() { # name engine(prefix|fixed|fixedmutant) seeds(old|new)
  W=$S/wt-$1; rm -rf $W; git -C $R worktree add -q --detach $W HEAD; cd $W
  rm -rf testdata/fuzz/FuzzXDeltaEnvelope
  [ $2 = prefix ] && cp $S/zeros3.pre-fix.go zeros3.go
  [ $2 = fixedmutant ] && mut
  [ $3 = old ] && cp $OLDSEEDS zeros3_authority_test.go
  go test -c -o /dev/null . 2>/dev/null   # warm the plain build outside the timed window
  s=$(date +%s.%N); go test -run '^$' -fuzz '^FuzzXDeltaEnvelope$' -fuzztime 45s -fuzzminimizetime 1x . \
     -args -test.fuzzcachedir=$O/cache-$1 > $O/$1.log 2>&1; rc=$?
  e=$(python3 -c "print(round($(date +%s.%N)-$s,1))")
  ex=$(grep -o 'execs: [0-9]*' $O/$1.log | tail -1); nw=$(grep -o 'new interesting: [0-9]*' $O/$1.log | tail -1)
  why=$(grep -m1 -o 'zeros3_[a-z_0-9]*\.go:[0-9]*: .*\|panic: .*' $O/$1.log)
  cr=$(ls testdata/fuzz/FuzzXDeltaEnvelope 2>/dev/null | wc -l); [ $cr -gt 0 ] && cp -r testdata/fuzz/FuzzXDeltaEnvelope $O/crashers-$1
  echo -e "$1\trc=$rc\t${e}s (incl. instrumented build)\t${ex:-execs: n/a}\t${nw:-}\t${why:-none}\tcrashers=$cr\tcachefiles=$(find $O/cache-$1 -type f 2>/dev/null | wc -l)" >> $O/table.tsv
  cd $R; git worktree remove --force $W
}
: > $O/table.tsv
leg prefix-old prefix old; leg prefix-new prefix new
leg fixed-old fixed old; leg fixed-new fixed new
leg fixedmutant-old fixedmutant old; leg fixedmutant-new fixedmutant new
echo ALLDONE >> $O/table.tsv

#!/bin/bash
# family.sh SET NAME LAYOUT: the whole F56 procedure for one family, same for development and held-out sets.
#   1. push every image in order to the pin (serving default, online maintenance, quiet period, read-back, verify -deep)
#   2. offline passes on copies, each followed by gc -apply, repack -apply -max-live-percent 100, gc -apply and
#      verify -deep: "settled" (nothing else: the pin store fully repacked), "canon" (authority optimize -apply
#      -canonical, the mixed profile) and "archive" (-canonical -archive -profile archive)
#   3. pull lane (unpacking consumer, file reads) and incpull lane on pin, canon and archive, with the candidate binary
# Output: raw/SET/NAME-*.jsonl and raw/SET/NAME-{settled,canon,archive}.txt. Stores: /tmp/f56keep/SET-NAME-*.
set -u
set_=$1; name=$2; layout=$3
F=/home/user/f56; R=$F/raw/$set_; mkdir -p $R /tmp/f56keep
K=/tmp/f56keep/$set_-$name
# LANES_ONLY=1: the stores of an earlier run are kept; only the pull and incpull lanes run again (their files are replaced)
if [ "${LANES_ONLY:-0}" != 1 ]; then
$F/bin/f56panel -bin $F/bin/zeros3-pin -arm pin -work /tmp/f56w/$name -out $R/$name-push.jsonl -layout $layout -keys named -online -keep $K-pin > /tmp/f56-$name-push.log 2>&1 || { echo "push failed"; tail -5 /tmp/f56-$name-push.log; exit 1; }
offline() { # offline ARM OPTIMIZE_FLAGS...
  local arm=$1; shift
  rm -rf $K-$arm; cp -a $K-pin $K-$arm
  { echo "# offline $arm pass on a copy of the pin store, $(date -u +%FT%TZ), bin $(sha256sum $F/bin/zeros3-pin | cut -c1-12)"
    echo "before $(du -sb $K-$arm | cut -f1)"
    : > $R/$name-$arm-time.txt
    if [ $# -gt 0 ]; then
      python3 $F/code/timeit.py optimize $F/bin/zeros3-pin authority optimize -store $K-$arm -apply "$@" > $R/$name-$arm-plan.json 2>> $R/$name-$arm-time.txt
      tail -1 $R/$name-$arm-time.txt
    fi
    for st in "gc -apply" "repack -apply -max-live-percent 100" "gc -apply"; do python3 $F/code/timeit.py "$st" $F/bin/zeros3-pin $st -store $K-$arm > /dev/null 2>> $R/$name-$arm-time.txt; tail -1 $R/$name-$arm-time.txt; done
    echo "after $(du -sb $K-$arm | cut -f1)"
    $F/bin/zeros3-pin verify -store $K-$arm -deep 2>&1 | tail -1
  } > $R/$name-$arm.txt 2>&1
  cat $R/$name-$arm.txt
}
offline settled
offline canon -canonical
offline archive -canonical -archive -profile archive
fi
if [ "${LANES_ONLY:-0}" = 1 ]; then rm -f $R/$name-pull.jsonl $R/$name-incpull.jsonl; fi
for st in pin canon archive; do
  $F/bin/f56panel pull -bin $F/bin/zeros3-cand -arm $name-$st -work /tmp/f56w/$name-pull -out $R/$name-pull.jsonl -layout $layout -keys named -existing $K-$st -images 1 -reps 3 -files 24 > /tmp/f56-$name-pull.log 2>&1 || { echo "pull $st failed"; tail -3 /tmp/f56-$name-pull.log; }
  n=$(wc -l < $layout/images.jsonl)
  for from in $((n-1)) $((n-2)); do
    [ $from -ge 1 ] || continue
    $F/bin/f56panel incpull -bin $F/bin/zeros3-cand -arm $name-$st-from$from -work /tmp/f56w/$name-inc -out $R/$name-incpull.jsonl -layout $layout -keys named -existing $K-$st -from $from -reps 2 > /tmp/f56-$name-inc.log 2>&1 || { echo "incpull $st $from failed"; tail -3 /tmp/f56-$name-inc.log; }
  done
done
[ "${LANES_ONLY:-0}" = 1 ] || python3 $F/code/summ.py $R/$name-push.jsonl
python3 $F/code/pull_summary.py $R/$name-pull.jsonl
python3 $F/code/inc_summary.py $R/$name-incpull.jsonl

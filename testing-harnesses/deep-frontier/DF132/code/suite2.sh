#!/bin/bash
# suite2.sh TESTBIN S: every test of the files that drive pack-writing maintenance and are not in suite.sh, both modes, four jobs
cd "$(git rev-parse --show-toplevel)"; export B=$1 S=$2; mkdir -p $S/t
grep -hoE "^func Test[A-Za-z0-9_]+\(t \*testing.T" $(grep -lE "compactStore\(|repackStore\(|maintainOnline\(|b5Repack\(|authCompactOpts|stagePack\(" *_test.go) | sed 's/func //; s/(.*//' |
 grep -vE "^Test(Pack|Compact|C13|Repack|Tier|Bundle|DF2[0-9]|DF31|DF33|DF34|DF35|DF38|DF44|DF45|DF46|DF47|DF48|DF51|DF52|DF55|DF59|DF61|DF62|DF74|DF76|DF83|DF85|B4|B5|B6|B7|P2|P3|FB03|FB08|FB10|DF82|DF90|DF92|DF101|DF102|DF11[678]|DF12[5-9]|DF13|GC|Verify|Repair|Scrub|Remote)|CrashMatrix" | sort > $S/t/list2
split -n r/4 $S/t/list2 $S/t/l2.
run() { [ $1 = r ] && export ZEROS3_G1_RETIRE_ALL=1; skip='^$'; [ $1 = r ] && skip='^TestAuthority|^TestXDelta'
timeout 1500 $B -test.v -test.run "^($(paste -sd'|' $2))\$" -test.skip "$skip" > $S/t/$1-${2##*.}.txt 2>&1; echo "$1-${2##*.} exit $? pass $(grep -c '^--- PASS' $S/t/$1-${2##*.}.txt) fail $(grep -c '^--- FAIL' $S/t/$1-${2##*.}.txt) skip $(grep -c '^--- SKIP' $S/t/$1-${2##*.}.txt)"; }
export -f run
for m in n r; do for l in $S/t/l2.*; do echo $m $l; done; done | xargs -P 4 -L1 bash -c 'run "$0" "$1"'

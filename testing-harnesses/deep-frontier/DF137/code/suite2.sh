#!/bin/bash
# suite2.sh TESTBIN OUT: DF132-DF137 and every test of the files that drive pack-writing maintenance and are not in suite.sh, both modes, four jobs
cd /home/user/zeros3; export B=$1 T=$2; mkdir -p $T
{ grep -hoE "^func Test[A-Za-z0-9_]+\(t \*testing.T" $(grep -lE "compactStore\(|repackStore\(|maintainOnline\(|b5Repack\(|authCompactOpts|stagePack\(" *_test.go) | sed 's/func //; s/(.*//' |
 grep -vE "^Test(DF(24|27|28|37|41|125|126|127|128|129|130|131|43|45|46|47|51|53|54|84|94|95|101|118|30|32|33|34|39|72|85|105|109|110|116|23|29|16|25|22|31|20|36|42|70|79|15|17|96|106|107|111|112|113|114|115|117|122|135|26|35|38|44)|B5|B6|B7|B8|B9|B10|Pack|Compact|Repack|Tier|Remote|Scrub|Repair|Bundle|Revert|Transfer|Native|P1C)|CrashMatrix"; grep -hoE "^func Test[A-Za-z0-9_]+" zeros3_df13[234567]_test.go | sed 's/func //'; } | sort -u | sort -R --random-source=<(yes) > $T/list
split -n r/4 $T/list $T/l.
run() { [ $1 = r ] && export ZEROS3_G1_RETIRE_ALL=1; skip='^$'; [ $1 = r ] && skip='^TestAuthority|^TestXDelta'; o=$T/$1-${2##*.}.txt
timeout 1500 $B -test.v -test.run "^($(paste -sd'|' $2))\$" -test.skip "$skip" > $o 2>&1; echo "$1-${2##*.} exit $? pass $(grep -c '^--- PASS' $o) fail $(grep -c '^--- FAIL' $o) skip $(grep -c '^--- SKIP' $o)"; }
export -f run
for m in n r; do for l in $T/l.*; do echo $m $l; done; done | xargs -P 4 -L1 bash -c 'run "$0" "$1"'

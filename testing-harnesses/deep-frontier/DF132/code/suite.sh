#!/bin/bash
# suite.sh TESTBIN S: pack, maintenance, tier, remote, transfer and optimizer suites; normal (n) and retire-all (r), four jobs
cd "$(git rev-parse --show-toplevel)"; export B=$1 S=$2; mkdir -p $S/t
run() { [ $1 = r ] && export ZEROS3_G1_RETIRE_ALL=1; skip='CrashMatrix'; [ $1 = r ] && skip='CrashMatrix|^TestAuthority|^FuzzAuth|ProducerMutations|ProducerIdentity'
timeout 1500 $B -test.v -test.run "$3" -test.skip "$skip" > $S/t/$1-$2.txt 2>&1; echo "$1-$2 exit $? pass $(grep -c '^--- PASS' $S/t/$1-$2.txt) fail $(grep -c '^--- FAIL' $S/t/$1-$2.txt) skip $(grep -c '^--- SKIP' $S/t/$1-$2.txt)"; }
export -f run
for m in n r; do printf "$m %s\n" "a Test(Pack|Compact|C13|Repack|Tier|Bundle|DF20|DF21|DF22|DF23|DF24|DF27|DF28|DF29)" "b Test(DF31|DF33|DF34|DF35|DF38|DF44|DF45|DF46|DF47|DF48|DF51|DF52|DF55|DF59|DF61|DF62|DF74|DF76|DF83|DF85)" "c Test(B4|B5|B6|B7|P2|P3|FB03|FB08|FB10|DF82|DF90|DF92|DF101|DF102)" "d Test(DF116|DF117|DF118|DF125|DF126|DF127|DF128|DF129|DF130|DF131|DF132|GC|Verify|Repair|Scrub|Remote)"; done | xargs -P 4 -L1 bash -c 'run "$0" "$1" "$2"'

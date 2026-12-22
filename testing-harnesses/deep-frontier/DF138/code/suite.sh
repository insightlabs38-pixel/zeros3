#!/bin/bash
# suite.sh BIN OUTDIR: DF135's focused groups with DF132-DF134 and DF138 and the pack groups, both modes (MODES="n r"), four jobs
cd /home/user/zeros3; export B=$1 T=$2; mkdir -p $T
run() { [ $1 = r ] && export ZEROS3_G1_RETIRE_ALL=1; skip='CrashMatrix'; [ $1 = r ] && skip='CrashMatrix|^TestAuthority|^FuzzAuth|^FuzzXDelta|^TestXDelta|ProducerMutations'
s=$(date +%s); timeout 1500 $B -test.v -test.run "$3" -test.skip "$skip" > $T/$1-$2.txt 2>&1; echo "$1-$2 exit $? pass $(grep -c '^--- PASS' $T/$1-$2.txt) fail $(grep -c '^--- FAIL' $T/$1-$2.txt) skip $(grep -c '^--- SKIP' $T/$1-$2.txt) $(( $(date +%s)-s ))s"; }
export -f run
for m in ${MODES:-n r}; do
printf "$m %s\n" "a 'TestDF(24|27|28|37|41|125|126|127|128|129|130|131|132|133|134|138)'" "b 'TestDF(43|45|46|47|51|53|54|84|94|95|101|118)'" "c 'Test(DF30|DF32|DF33|DF34|DF39|DF72|DF85|DF105|DF109|DF110|DF116|Authority.*(Delta|XD|Window|Optimiz|ZN7))'" "d 'Test(DF23|DF29|DF16|DF25|Q1|B5|DF22|DF31|DF20|DF36|DF42|DF70|DF79)'" "e 'Test(B6|B7|B8|B9|B10|DF15|DF17|DF96|DF106|DF107|DF111|DF112|DF113|DF114|DF115|DF117|DF122|FB12|FB14|P8|Dcore|XDelta|DF135)'" "f 'Test(Pack|Compact|Repack|Tier|Remote|Scrub|Repair|Bundle|Revert|Transfer|Native|P1C|DF26|DF35|DF38|DF44)'"
done | xargs -P 4 -L1 bash -c 'run "$0" "$1" "$2"'
echo alldone

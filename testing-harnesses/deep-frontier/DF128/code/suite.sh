#!/bin/bash
# suite2.sh BIN S: both modes, four jobs; crash matrices and tests that skip apart
cd /home/user/zeros3; export B=$1 S=$2
run() { [ $1 = r ] && export ZEROS3_G1_RETIRE_ALL=1; skip='CrashMatrix'; [ $1 = r ] && skip='CrashMatrix|^TestAuthority|^FuzzAuth|^FuzzXDelta|^TestXDelta|ProducerMutations'
timeout 1500 $B -test.v -test.run "$3" -test.skip "$skip" > $S/t/$1-$2.txt 2>&1; echo "$1-$2 exit $? pass $(grep -c '^--- PASS' $S/t/$1-$2.txt) fail $(grep -c '^--- FAIL' $S/t/$1-$2.txt) skip $(grep -c '^--- SKIP' $S/t/$1-$2.txt)"; }
export -f run
for m in n r; do printf "$m %s\n" "a TestDF(128|125|126|24|27|28|37|41|127)" "b TestDF(43|45|46|53|54|84|94|95|101|118)" "c Test(DF30|DF32|DF33|DF34|DF39|DF72|DF85|DF105|DF109|DF110|DF116|Authority.*(Delta|XD|Window|Optimiz|ZN7))" "d Test(B6|B7|B8|B9|B10|DF15|DF16|DF17|DF25|DF31|DF36|DF42|DF70|DF79|DF96|DF106|DF107|DF111|DF112|DF113|DF114|DF115|DF117|FB12|FB14|P8|Dcore|XDelta)"; done | xargs -P 4 -L1 bash -c 'run "$0" "$1" "$2"'
echo alldone

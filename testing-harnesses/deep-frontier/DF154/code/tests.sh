#!/bin/bash
# tests.sh BIN: the focused selection, three processes in each storage mode; the last lines of each go to $S/tests
b=$1; cd $R; mkdir -p $S/tests
A='^(TestDF154.*|TestDF138.*|TestDF139CombinedForms|TestB6(JointSelection|DeterministicPlan|HistoryApplyConverges))$'
B='^(TestDF84.*|TestDF135ZW4|TestDF30(ZW3RoundTrip|WindowedLifecycle|WindowedAblation)|TestDF94WindowedLocalities|TestDF128SteppedWindowed|TestDF24PlanCache(Exact|ApplyEquivalent|Damage|Params)|TestDF136Transfer|TestAuthorityWindowedDelta|TestAuthorityPlanCacheNeverHidesPhysicalCorruption)$'
C='^TestDF45Producer(Identity|Mutations|ChangeInvalidates)$'
run() { local t0=$(date +%s); env $3 $b -test.run "$2" -test.v -test.timeout 600s > $S/tests/$1.txt 2>&1; echo "$1 exit $? $(grep -c '^--- PASS' $S/tests/$1.txt) pass $(grep -c '^--- FAIL' $S/tests/$1.txt) fail $(grep -c '^--- SKIP' $S/tests/$1.txt) skip $(($(date +%s)-t0)) s"; }
date +%T; (run A-normal "$A" X=1 & run B-normal "$B" X=1 & run C-normal "$C" X=1 & wait); (run A-retire "$A" ZEROS3_G1_RETIRE_ALL=1 & run B-retire "$B" ZEROS3_G1_RETIRE_ALL=1 & wait); date +%T

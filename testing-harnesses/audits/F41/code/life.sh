#!/bin/bash
# life.sh ARM RTT LABEL [env...]: one lifecycle run of ARM (pin|cand|pinAA) at shaped RTT ms.
arm=$1 rtt=$2 label=$3; shift 3
bin=/home/user/f41/bin/pin.test; [ "$arm" = cand ] && bin=/home/user/f41/bin/cand.test
cd /tmp && env F41_RTT_MS=$rtt "$@" $bin -test.run '^TestF41LabLifecycle$' -test.v -test.count=1 2>&1 \
 | grep -E '^F41 phase|FAIL|panic' | sed "s/^/arm=$arm rtt=$rtt label=$label /"

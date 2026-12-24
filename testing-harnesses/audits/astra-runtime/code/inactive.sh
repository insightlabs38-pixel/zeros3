#!/bin/bash
# The decoder-only VX and A both leave the ordinary pipeline untouched.
# Exercise a fresh bulk-only cell with and without the preexisting span
# collector, and inject a single initial cost observation in matched arms.
set -euo pipefail
unset HOLD ZEROS3_G1_RETIRE_ALL AUTH HISTORY2 SIDE VERSIONS FOOTPRINT PRIME_LONG ZEROS3_WINDOW_CACHE_MIB NOTRACE OBSERVE_LONG
export CASES='bulk/0/4/196' OBSERVE_WIN=1
case "$4" in
 disabled) export ZEROS3_WINDOW_CACHE_MIB=0; order='VX X A A X VX';;
 natural) export OBSERVE_LONG=1; order='A VX X X VX A';;
 seeded) export PRIME_LONG=1 OBSERVE_LONG=1; order='X A VX VX A X';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in A) bin=$1;; VX) bin=$2;; X) bin=$3;; esac
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=0 PRIME_LONG=${PRIME_LONG:-0} set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done

#!/bin/bash
# Same Go tool ranges each time, all streams on a single execution path.
# Preserve two eligible workers to let the store count streams on two Ps.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT PROFILE
export PERIOD_US=5000 GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2 NOTRACE=1 ZEROS3_WINDOW_CACHE_MIB=0 APART=1 CASES='exe/4481/3/510'
case "$3" in
 serial) export ZEROS3_PIPE_STREAMS=0;order='XP AE AE XP';;
 workers) export ZEROS3_PIPE_STREAMS=3;order='AE XP XP AE';;
 common) export ZEROS3_PIPE_STREAMS=0 APART=0;order='AE XP XP AE';;
 null) export ZEROS3_PIPE_STREAMS=0;order='XX XP XP XX';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in XP|XX) bin=$1;; AE) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=1 AUTH=0 APART=$APART streams=$ZEROS3_PIPE_STREAMS set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done

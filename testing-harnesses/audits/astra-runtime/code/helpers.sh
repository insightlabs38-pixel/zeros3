#!/bin/bash
# Compare per-stream FIFO windows with shared nonblocking decoder slots.
set -euo pipefail
unset SIDE AUTH HOLD HISTORY2 ZEROS3_G1_RETIRE_ALL NOTRACE ZEROS3_PIPE_WORKERS ZEROS3_PIPE_STREAMS FOOTPRINT PRIME_LONG OBSERVE_WIN OBSERVE_XD
case "$3" in
 quiet) export CASES='exe/0/1/72 bulk/0/1/112 exe/4973/3/108'
 order='N O O N';;
 busy) export SIDE='tiny medium' CASES='bulk/0/1/84 exe/0/1/64'
 order='O N N O';;
 coupled) export AUTH=1 HISTORY2=1 SIDE='long-hist2 long-hist3' CASES='exe/0/1/72 bulk/0/1/84+scrub'
 order='N O O N';;
 wide) export ZEROS3_PIPE_STREAMS=4 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/4/104 bulk/0/4/144'
 order='O N N O';;
 held) export AUTH=1 NOTRACE=1 HOLD=1 SIDE='long-hist4 tiny' CASES='exe/6145/2/100 exe/0/1/48'
 order='N O O N';;
 *) exit 2;;
esac
for arm in $order; do
 case "$arm" in N) bin=$1;; O) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 "$bin" -test.run '^TestAstraLab$'
done

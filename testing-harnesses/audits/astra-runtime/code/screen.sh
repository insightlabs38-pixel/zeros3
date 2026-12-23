#!/bin/bash
set -eu
binary=$1
export CASES='exe/0/1/1 tiny/0/1/1000 exe/4/4/1200 medium/0/1/120 bulk/0/1/32 exe/2048/4/120 exe/0/1/20 exe/0/4/32 exe/256/4/240+scrub'
for k in 0 0 256 1024; do
 echo "RUN_KIB=$k"
 RUN_KIB="$k" "$binary" -test.run '^TestAstraLab$'
done

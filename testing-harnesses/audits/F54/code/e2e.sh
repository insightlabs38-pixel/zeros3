#!/bin/bash
# e2e.sh SET FAMILY ARM RUN: import one family over S3 with online maintenance, quiet, read back, verify -deep.
S=/home/user/f54src; set=$1 fam=$2 arm=$3 run=$4
$S/s3panel -lane import -online -reads -sys zeros3 -bin $S/zeros3-$arm -arm $arm-$run -clean=true -work /tmp/e2ew/$arm \
  -out $S/raw-e2e/$set-$fam.jsonl -corpus /tmp/e2e/$set -only $fam > /tmp/e2ew-$arm.txt 2>&1 || { echo "FAILED $set $fam $arm $run"; tail -c 600 /tmp/e2ew-$arm.txt; }

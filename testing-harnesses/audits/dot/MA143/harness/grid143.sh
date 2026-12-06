#!/usr/bin/env bash
set -euo pipefail
bin=$1
export GOMAXPROCS=2
for round in 1 2 3 4 5; do
 if ((round%2==0)); then order='handle open'; else order='open handle'; fi
 for shape in one grouped alternating; do
  for path in raw verified serial-dict; do
   for width in 4096 65536; do
    for mode in $order; do
     echo "PAIR143 $round $mode $shape $path $width"
     ZS_MA143_MODE=$mode ZS_MA143_SHAPE=$shape ZS_MA143_PATH=$path ZS_MA143_WIDTH=$width taskset -c 0,1 "$bin" -test.run '^TestMA143SourceProbe$' -test.timeout=40s
    done
   done
  done
 done
done

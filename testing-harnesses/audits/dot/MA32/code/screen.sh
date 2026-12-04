#!/usr/bin/env bash
set -euo pipefail
n=$(realpath "$1")
bash code/run.sh "$n" compile stock
bash code/run.sh "$n" exact stock
echo MA32_STOCK_PASS
for v in probe noroot ranges closure hash gate fifo queue;do
 echo "MA32 $v START"
 if bash code/run.sh "$n" compile "$v" && bash code/run.sh "$n" exact "$v";then
  case "$v" in
   probe) regex='^BenchmarkMA32Probe$';;
   noroot) regex='^BenchmarkMA32Dormant$';;
   ranges|hash) regex='^BenchmarkMA32NativeRanges$';;
   closure) regex='^BenchmarkMA32Reach$';;
   gate) regex='^BenchmarkMA32Gate$';;
   fifo) regex='^BenchmarkMA32FIFOMemo$';;
   queue) regex='';;
  esac
  if [[ -n $regex ]];then
   if bash code/run.sh "$n" pairs "$v" "$regex";then python3 code/summarize.py "$v" > "raw/metrics-$v.tsv";echo "MA32 $v PASS"; else echo "MA32 $v BENCH_FAILED";fi
  elif "variants/queue.test" -test.run '^TestMA32(Queue|LateClone|OptionalWaiter)' -test.v > raw/queue-behavior.log 2>&1; then
   echo MA32_QUEUE_PASS
  else
   echo MA32_QUEUE_FAILED
  fi
 else
  echo "MA32 $v PRECHECK_FAILED"
 fi
done
echo MA32_INDEPENDENT_COMPLETE

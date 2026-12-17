#!/bin/sh
# usage: df80load.sh <testbin> <label>  — 6 concurrent copies x count 5 of TestDF80Readahead (retire-all)
bin=$1; lab=$2; d=$(mktemp -d); root=$(git rev-parse --show-toplevel)
for i in 1 2 3 4 5 6; do
  (cd "$root" && ZEROS3_G1_RETIRE_ALL=1 "$bin" -test.run '^TestDF80Readahead$' -test.count 5 -test.v > "$d/$i.log" 2>&1) &
done
wait
p=$(cat $d/*.log | grep -c -- '--- PASS: TestDF80Readahead/sequential')
f=$(cat $d/*.log | grep -c -- '--- FAIL: TestDF80Readahead/sequential')
echo "$lab sequential pass=$p fail=$f"
cat $d/*.log | grep -h 'bytes fetched' | head -5
rm -rf "$d"

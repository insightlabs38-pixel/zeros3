#!/bin/bash
# shard-demo.sh OUT SRC_HASH ALL_TESTS: qualify the pin's full root suite as 3 shards with durable receipts, interrupting shard 1
# part way and resuming it, then aggregate. Shards run one after another on this host (4 CPUs); on N hosts they would
# run side by side (modeled, not measured). Env: ENG, T1RUN, F26Q, CACHE.
set -u
out=$1 src=$2
mkdir -p "$out"
cp "$3" "$out/all-tests.txt"
cd "$ENG"
"$F26Q" plan -tests "$out/all-tests.txt" -costs testing-harnesses/z4/t1/costs-normal.json -shards 3 -source "$src" -out "$out" | tee "$out/plan.log"
run_shard() { # i extra...
	local i=$1; shift
	"$T1RUN" -mode normal -strict -root "$ENG" -cache "$CACHE" -tests "$out/shard-$i.txt" -evidence "$out/ev-$i$SUFFIX.json" \
		-summary "$out/shard-$i$SUFFIX.tsv" "$@" > "$out/run-$i$SUFFIX.log" 2>&1
	echo "shard $i$SUFFIX exit $?" | tee -a "$out/demo.log"
}
SUFFIX="" run_shard 0 -fresh
# shard 1: interrupted after 120 s (SIGINT, as a lost machine or a preemption)
( SUFFIX="-cut" run_shard 1 -fresh ) & pid=$!
sleep 120; pkill -INT -P $pid -f "t1run" ; wait $pid
"$F26Q" receipt -plan "$out/plan.json" -shard 1 -evidence "$out/ev-1-cut.json" -out "$out/r1-cut.json" >> "$out/demo.log" 2>&1; echo "receipt of the cut shard: exit $?" >> "$out/demo.log"
SUFFIX="" run_shard 2 -fresh
for i in 0 2; do "$F26Q" receipt -plan "$out/plan.json" -shard $i -evidence "$out/ev-$i.json" -out "$out/r$i.json" >> "$out/demo.log" 2>&1; done
"$F26Q" aggregate -plan "$out/plan.json" -out "$out/agg-partial.json" "$out/r0.json" "$out/r2.json" >> "$out/demo.log" 2>&1; echo "aggregate without shard 1: exit $?" >> "$out/demo.log"
# resume: rerun shard 1 without -fresh; the tests that completed before the cut are reused from the cache
SUFFIX="" run_shard 1
"$F26Q" receipt -plan "$out/plan.json" -shard 1 -evidence "$out/ev-1.json" -out "$out/r1.json" >> "$out/demo.log" 2>&1
"$F26Q" aggregate -plan "$out/plan.json" -out "$out/agg.json" "$out/r0.json" "$out/r1.json" "$out/r2.json" >> "$out/demo.log" 2>&1; echo "aggregate: exit $?" >> "$out/demo.log"
cat "$out/demo.log"

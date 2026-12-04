# Reproduce MA3

Use exact Q1 tested source `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`, Linux amd64 and Go 1.27.0. Create four detached worktrees: base, span, short and open. Copy `code/ma3_probe_linux_test.go` to each. Apply exactly one of the three corresponding patches to each variant after `git apply --check`; short already contains span. In each checkout:

```bash
GOMAXPROCS=4 go test -c -o "$OUT/ma3-$variant.test" .
```

Run `bash code/ab.sh "$OUT" > "$OUT/ab.txt"` from this audit directory, then `python3 code/summary.py "$OUT/ab.txt"`. The timing script intentionally runs one test process at a time. Baseline and each variant run the exact same fixture and comparison lane. Lookup truth is verified before timing. See `raw/qualification.txt` and `code/qualify.sh` for native tests.

No real store, workloads, concurrent latency distribution or physical storage change. If the layered resident/DF21 mix changes, rerun both cache-eligible and cold benchmarks on the live tip and regenerate the source map before integrating.

For the open variant's bounded existing fuzz target: `GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzDF21LocatorRun$' -parallel 2 -fuzztime 10s -fuzzminimizetime 1x .`. See the receipt for outcome. Perf measurements did not overlap with qualification.

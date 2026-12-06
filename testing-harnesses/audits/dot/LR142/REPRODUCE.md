# LR142 reproduction

Start at selected MA216 on closed DF45 (raw source SHA in PLAN.md).
Apply patches/gap-cap-lab.patch with zero fuzz to an isolated normal
native test package. Copy code/native_prefetch_test.go.txt to
lr142_test.go. Build the root test binary using Go 1.27.0 and
GOFLAGS="-p=1 -buildvcs=false"; preserve the unmodified fixture input.
Run with LR142_REPS=5 and LR142_INPUT=/path/to/exact/MA216/zeros3.go,
-test.run '^TestLR142NativePrefetch$' -test.v; taskset two logical CPUs.
The main run cycles arm order for each rep. Cache holds 2 or 64 MiB;
transport has per-GET startup delay and per-stream throughput
(4 ms/250 MB/s and 12 ms/12 MB/s). No aggregate link contention model.
Policy 0 is stock, policy 1 is overlap-only, policy 2 bounds merged spans.
Eight workload geometries include explicit warmed in-memory holes and
vary both widths and consumer fanout. Fetched payloads are verified
against exact input bytes; no downstream pack protection is disabled,
but this replay bypasses pack decode and persistent disk cache.

Run code/oracle.py with Python 3 and summarize.py on native-panel.log.
Compare cap-DP to exhaustive partition enumeration at 120 inputs ×
three parallelisms × two request budgets. Cold only, no page-state or
admission prediction; objective uses total request costs plus weighted
max request costs. The original pilot's 2ms/125MB/s link did not join
the sparse 14-page stride; the main panel tests a stronger 4ms/250MB/s
join regime explicitly, not as independently held-out production data.

Raw archive joins the parts lexicographically as tar.gz. Its summaries
include median values and median paired total and p95 ratios.

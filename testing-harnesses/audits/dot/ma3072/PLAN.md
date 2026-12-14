# MA3072 · Signed LIST and PUT contention follow-up

MA3069 materially shortened the first seek's critical section but warm
single-client timing was noisy. Test the same pinned capture experiment with
concurrent signed LIST/PUT, plus unchanged A/A. PUT keys are outside the
listed prefix so byte-exact LIST bodies are required throughout. Separate
trusted warm namespace page-cache behavior from a test-only no-admission
page cache; both use real files (not certified cold disk). Interleave mode
order at each temperature, compare LIST p50/p95 and PUT p50/p95 with A/A,
and require successful durable writes and report page-read counts. Use race
validation only for correctness, not as throughput evidence. Hold default
if warm or PUT paths show a reproducible regression unexplained by A/A.

# LR97: avoid queuing whole opens over a proof-only allocation gain

The current V4 verifier has a bounded queue per proof, not a global
quota. Using temporary worker credits with exact serial fallback
cut allocation at 24 concurrent proofs. Under the 4-Go-processor,
28 MiB GOMEMLIMIT run, it used 0.336× the selected proof allocation,
0.954× batch elapsed and 0.928× release-to-completion p95. Strict
admission that blocked whole proofs instead ran at 1.552× batch
elapsed. Both modes still hashed and checked the same bytes.

That proof-only advantage did not transfer to actual SharedOpen.
On a fixed verified 4,200-object store, a nonblocking full-open
credit preview allocated 0.980× at 12 readers but had 1.168×
batch elapsed and p95. At 24 readers, elapsed was 0.995× and
allocation 0.977×. Twelve rotated baseline/candidate comparisons
per reader count. Preserve the preview without changing the default.

These are local warm reads. Release-to-completion p95 includes
scheduling/admission delay, unlike service-only timing. End-of-burst
live allocation is not peak RSS. The measurement separates actual
CPU time from wall, and tests a tight Go heap pressure limit rather
than asserting it prevents OOM on another machine. Independent
failed-checksum and successful proofs passed together under race.

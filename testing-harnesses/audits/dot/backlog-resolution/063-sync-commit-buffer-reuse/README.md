# DF88: request-local chunk buffer reuse for native sync commit

Independent DF135 source patch against `6a8f18084021014b79f5b379c56c77554baa746e`, pristine engine `09f279f0e8ef237400e423185b922abaf96ff9e2`, candidate `2587ea8645179571df294343eb6399b80cfa1d1a`. DF88 noted per-loose-chunk allocation in sync commit. Reuse a request-private loose buffer and the existing pack-handle decode scratch; every referenced byte is still fully read, SHA-256 checked against its content name, and included in the fresh whole-object SHA-256 and MD5. The hashes consume the bytes synchronously. Virtual fallback still returns its own bytes and completes the physical write before advancing. No cache-trust, publication, format, or wire change. A large exceptional loose file may be read, but its backing buffer is not retained for another read.

## Actual native commit experiment

128 real loose CAS chunks of varying 16–112 KiB, then a separate 8 MiB actual native packed source. First commit publishes; subsequent idempotent commits still execute the same fresh chunk and object hashes. Two rotated stock/candidate repeats, six batches of three commits each. Exact version/ETag/size, whole bytes and deep verification checked, not just timings.

| Source | Stock allocated bytes / three commits | Candidate | Median elapsed across two repeats (stock→candidate) |
|---|---:|---:|---:|
| Loose | 28.02 MB | 0.989–0.998 MB | 96.6→90.0 ms; 87.5→79.4 ms |
| Packed | 26.69–26.70 MB | 2.097 MB | 81.9→86.6 ms; 83.6→78.2 ms |

This is a strong reduction in allocation traffic, modest loose-lane timing improvement, mixed packed elapsed. Do not claim a fixed global CPU or network throughput gain. The focused native fixture also runs in both ordinary and outer-retire modes.

## Focused qualification

Nine explicitly selected existing root tests passed each of ordinary and `ZEROS3_G1_RETIRE_ALL=1`: critical sync acceptance, ordinary missing/length/integrity refusals, idempotent/concurrent sync, precondition handling, body-only destination fallback, authority batch equivalence. The first exploratory selection included a broader closure-replication legacy-reader fixture which failed from an unavailable historical Git object in this projected checkout (ordinary) and missing expected authority base in outer-retire mode; both original failed receipts are retained. It was replaced with the direct body-only sync commit fallback test, not described as a passing legacy-reader check. Independent patch replay exact.

To reproduce, copy the test from code beside the exact owner or independently patched engine. Run `go test -v -run '^TestBacklogSync63$' zeros3.go zeros3_backlog_sync63_test.go` on each arm, then the existing focused root tests named in the raw final logs. Targeted concurrent race test passed; it checks four ordinary separate keys with independent exact hashes and deep verification.

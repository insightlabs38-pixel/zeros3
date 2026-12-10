# MA1038: qualified clean bounded window-index build

Tested reusable patch against integrated DF65/66 097a411. Unlike stock, anchor staging scales with active scanners rather than total chunks. Keep the on-disk format, sampling, probe order, basis references and verification unchanged.

- All 54 stock/new table pairs matched exactly for three rolling window widths, worker counts, empty/small inputs and known/locally hashed digests. Coded records matched byte for byte. Ordinary incomplete reads returned the expected error without leaking workers. Six focused and three race checks passed, including the native migration/reclaim and production windowed lifecycle. Linux amd64 and arm64 standalone builds passed.
- On 96 MiB Git TAR with four workers, sampled incremental Go heap was 67.7→22.9 MB with the same 16.8 MB table, accepted anchors and read bytes. Four-worker unrelated control 69.4–70.2→22.6 MB. In the one-worker cases the candidate stayed around 18 MB.
- File-backed Git 53 MiB allocated 38.6→14.4 MB. One-pass timings were mixed; normal Git improved with four workers, unrelated control slowed. This patch is qualified for the allocation bound, not a blanket speed guarantee. No claim of full-suite, transport or user-service latency testing.
- A serial scanner avoids handoff for one lane. For multiple lanes the producer cannot overwrite anchor arrays until its previous chunk has been inserted, and typed first-error state wakes all waiting lanes. Every slot decision remains in byte order.

# DF105 segment roll off the commit leader
**Disposition:** held, not a default patch. Independent candidate against owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, exact source blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

The candidate prepares at most one unpublished empty segment once an ordinary durable active segment crosses half the target size. It uses the original native format/header, exclusive writer, data and directory fsync, and sequence allocation. Leader consumes only a completed durable candidate, with v2 feature check and ordinary synchronous fallback. Pause/close drain preparation and discard only the empty unindexed file. Original recovery independently discards empty headers. The candidate leaves all record writes, fsync, publication units and seal proof unchanged.

Actual distinct 48 KiB objects, native ingest and publication path, paired stock/candidate/candidate/stock panels, single writer and both ext4 shrunk 1 MiB target (seven real rolls each) and tmpfs ordinary 32 MiB target (two real rolls each). Every trial closes, reopens and reads every acknowledged body exactly, then verifies deeply.

| median across repeated trials (ms) | stock | candidate |
|---|---:|---:|
| ext4 whole 160-write workload | 397.715 | 466.942 |
| ext4 roll-bearing request p50 | 3.188 | 2.392 |
| ext4 roll-bearing request p95 | 4.433 | 3.564 |
| ext4 ordinary request p50 | 1.871 | 2.062 |
| ext4 all-request p99 | 6.772 | 8.418 |
| tmpfs whole 1450-write workload | 536.772 | 506.849 |
| tmpfs roll-bearing request p50 | 0.232 | 0.188 |
| tmpfs all-request p99 | 1.012 | 0.968 |

Eight ext4 trials per lane, four tmpfs trials per lane. Ext4 roll latency improved but workload wall and ordinary/all-request latency regressed. Tmpfs benefit is small and not a durable-media conclusion. Wall variability preserved in raw logs. All four panels passed native concurrent writer/maintenance-seal and process-cut recovery; candidate-specific race run passed four tests including one injected speculative header-sync failure with stock fallback, completed unpublished header cleanup on close, concurrent writers and abrupt process exit. The child cut uses owned temporary stores; no power-loss or multi-host claim. No full gate.

Reproduce with exact owner and candidate.patch separately, both common tests and candidate-only test as appropriate, Go 1.27, GOMAXPROCS=2. Set ZEROS3_SEG220_EXT4 to an empty scratch parent on durable filesystem, ZEROS3_SEG220_CANDIDATE=1 only for candidate. Run common test names Roll/Concurrent/Recovery; candidate-specific race adds CandidateFailure/CandidateUnused. Preserve stock and candidate variants separately.

Further work if warranted: a rate/queue-aware preparation trigger, at most one failed speculative attempt per active segment, default-size durable-media roll economics, stronger staged publication/crash and existing test-hook qualification. The current candidate retries a failed speculative preparation on later eligible batches. Since actual ext4 workload and p99 regress, do not adopt or spend a full gate on it. Keep code for measured high-throughput or higher-latency devices, rather than shifting fsync costs to other requests and claiming a universal win.

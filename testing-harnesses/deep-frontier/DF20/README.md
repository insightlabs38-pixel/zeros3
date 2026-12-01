# DF20 · Ingestion throughput, online optimization and write amplification

## Decision

The largest write-path cost after ingest was not foreground work. It was
the archive placement that follows each optimization. Placement rewrote every
pack holding any raw record, which is nearly every pack, so optimizing after
each epoch rewrote the whole store each time. On the dev histories, lifecycle
writes reached **1.60×** the logical bytes ingested. An opt-in benefit rule
(`repack MinBenefit`, `optimize -finalize -finalize-min-benefit 0.25`)
rewrites a pack only when its dead bytes plus the probed DEFLATE saving reach
25% of the pack. With per-epoch optimization, lifecycle writes fell to
**1.10×** and final stores were 25–30% smaller. Placement keeps
arrival-ordered packs, so pruning drops whole packs instead of rewriting
them. Two defects were fixed. Online compaction
left stale shard-readiness bits, so the next loose PUT in that shard failed
until restart. Multipart completion now reuses verified part digests.
[Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Reproduce](REPRODUCE.md)

## Lifecycle (physical write_bytes / logical, store MiB)

The dev workload has 24 releases of TypeScript, grep tar and mime-db
(171 MiB), staggered over 16 epochs. After the last epoch, history is pruned
to 2 archived versions per key.

| Policy | Placement | Write amp. | Final | Mean / peak while arriving | Background CPU |
| --- | --- | ---: | ---: | ---: | ---: |
| raw (none) | — | 1.03 | 14.2 | 101.7 / 162.6 | 1 s |
| compress each epoch | — | 1.17 | 14.2 | 21.3 / 34.8 | 3 s |
| eager (whole store each epoch) | full → incremental | 1.60 → **1.11** | 8.6 → **6.1** | 6.3 / 8.6 | 430 s |
| scoped (changed families) | full → incremental | 1.60 → **1.10** | 8.6 → **6.0** | 6.3 / 8.6 | 177 s |
| settle (quiet 2 epochs) + compress | full → incremental | 1.32 → **1.28** | 7.0 → **5.9** | 14.2 / 25.6 | 49 s |
| settleraw (no compress) | full → incremental | 1.21 → 1.17 | 8.6 → 7.5 | 43.8 / 122.9 | 50 s |
| deferred (compress, optimize at end) | full | 1.24 | 5.7 | 21.3 / 34.8 | 47 s |
| lazy (optimize at end only) | full | 1.04 | 7.3 | 101.7 / 162.6 | 43 s |

Re-optimizing the whole store every epoch costs 9× the CPU of a settled or
deferred pass and buys only lower storage while histories arrive. Planner
CPU grows with the retained history, because each pass rebuilds its
candidates. [Dev rows](raw/lifecycle-dev.txt)

## Frozen held-out confirmation (caniuse-db, GNU sed, 104 MiB)

Seven of eight rule groups passed. [Verdict](raw/confirm-verdict.txt)

- **Incremental placement, scoped policy:** writes 0.85× (WA 1.37 → 1.16),
  final store 0.75×, CPU 0.99×.
- **Incremental placement, settle policy:** writes 0.97×, storage 1.00×.
- **Settle cost:** background CPU is 1.02× deferred's and 0.24× eager's.
- **Settle storage: FAILED.** Mean storage was 0.97× deferred's against the
  frozen 0.85×. A family that keeps receiving releases never settles, so
  settle falls back to deferred. A maximum-delay bound would be required.
- **Interrupted epoch:** eager optimization was cancelled 3 s into epoch 6.
  After restart, deep verify passed and the lifecycle completed exactly.
- **Multipart reuse:** CPU per MiB 0.92× / 0.93× and throughput
  1.07× / 1.11× at 1 and 4 clients.

## Foreground ingest (2 cores, signed HTTP, client in-process)

Medium releases reach 121 MB/s with 1 client and 198 MB/s with 16 (CPU-bound).
Large single PUTs reach 162 MB/s. Small members reach 9.2 MB/s at p50
1.0 ms and p99 2.8 ms (fsync-bound); one client physically writes 1.9× their
logical bytes, falling to 1.4× at 16 clients through group commit. A fully
duplicate pass writes no new data. On the server, medium PUT CPU is
**SHA-256 59%** (chunk and object digests 50%, pack body digest 27%,
publication read-back proof 23%), MD5 ETag 15%, CDC 8%, and file I/O 11%.
Each is a format, integrity or S3 requirement, so none was dropped.
[Ingest rows](raw/ingest-dev.txt) · [Attribution](raw/attribution.txt)

Multipart with 8 MiB parts ran 1.67× slower and used 38% more CPU per MiB
than a single PUT. The cause is that completion re-reads every part through
verified CAS reads, then re-runs CDC and every digest. With reuse, a re-cut
chunk that coincides with a part chunk keeps the digest that casRead just
verified and is not staged again. Results are identical by construction and
match single-PUT manifests in the differential tests. Reuse runs only on the
serial path; it did not pay where the pipelined path runs (≥32 MiB at one
client). The verified read and whole-object hash remain.
[A/B](raw/multipart-ab.txt)

## Backpressure, defects, limits

On a full 48 MiB tmpfs, PUTs fail as clean 500s in about 55 ms and leak no
staging space. All 68 acknowledged objects read back before and after
restart, and deep verify passes. The reserve-guarded optimizer refuses with
ENOSPC before staging. Deleting objects and running one maintenance pass
reclaimed 43 MB, and the refused PUT then succeeded. Refusal happens only
after streaming; no early 503/507 admission exists. Not run: S3 or remote
backends, memory-pressure injection, ARM, real media faults.
[Disk full](raw/diskfull.jsonl) · [Qualification](raw/qualification-summary.txt)

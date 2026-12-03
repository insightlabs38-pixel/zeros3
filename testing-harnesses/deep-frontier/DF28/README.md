# DF28 · Architectural convergence and the competitive frontier

**Verdict: DF28_CONVERGENCE_EFFECTIVE.** Measured as a whole system, the DF19–DF27 engine stores less than a
backup tool and serves faster than another S3 server. Its weak point is the CPU spent reaching that state. DF28
made the optimizer and its disposable cache cheaper. Plans, stored bytes and reads are unchanged: every lane
produced identical plans and pack bytes. It fixed one CRITICAL audit defect and folded in four audit patches.
The CPU gap to restic remains. [Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Ledger](LEDGER.md) · [Raw](raw/)

## Where the integrated engine stands (signed S3 lane, 346.4 MB, 5 families x 8 releases + tgz + random + small)

| system | allocated after ingest | after maintenance | maintenance | whole p50/p99 | 4 KiB range p50/p99 |
|---|---:|---:|---:|---:|---:|
| ZeroS3 start `e8e86c5` | 335.7 MB | 71.6 MB + 41.2 MB plan cache | 171–191 s wall, 289–408 CPU-s | 1.25–1.69 / 16–18 ms → 1.55 / 83 ms | 1.2–1.45 / 2.3 ms → 1.49 / 3.7 ms |
| **ZeroS3 DF28** | 335.7 MB | 71.6 MB + 41.2 MB | **141 s wall**, 393 CPU-s | 1.33 / 15 ms → 1.31 / 70 ms | 1.38 / 2.2 ms → 1.22 / 2.7 ms |
| RustFS 1.0.6 | 347.9 MB | (none) | none | 1.75–1.8 / 23–27 ms | 2.65–3.13 / 4.2–4.6 ms |
| restic 0.17.3 (backup only) | 110.4 MB | (none) | 3.8–4.4 CPU-s backup | restore 1.1–1.2 s, all | (no ranges) |

Arrows show ingest state → after maintenance. PUT rate: ZeroS3 183–227 MB/s, RustFS 152–182 MB/s.
- **Storage.** The authoritative store is 35% smaller than restic's encrypted repository and 79% smaller than RustFS.
  The disposable plan cache is 58% of the store after one pass, so total allocation equals restic's.
- **Reads.** ZeroS3 beats RustFS on p50, while ranges cost half as much. Delta reconstruction raises the whole-object
  p99 from 15–18 ms to 70–83 ms after maintenance. That tail is the price of the storage gain.
- **CPU.** A cold whole-store optimize costs about 100 times restic's backup CPU. This is the largest system gap.
  It is first-pass work (indexing, matching, encoding, proving), which the plan cache cannot help.
- MinIO is NOT RUN: its binaries now return HTTP 410. Real cloud, power loss and real media are NOT RUN.

## Engine changes (all default on research/next; no persistent format change)

| change | evidence (identical plans in every row) |
|---|---|
| **Plan cache lifecycle.** A complete pass (whole store, nothing deferred or capped) evicts every entry it did not use. Entries for pruned contents, superseded base lists, another executable or policy go. Estimates stay live with their shortlist. Scoped passes evict down to the budget less what they could not write (F10-001). The budget counts allocated blocks (F10-004). Entries are evicted while the filesystem is short. The space gate trims the cache before it refuses a payload (F10-002), with headroom and back-off (F14-002). | DF20 lifecycle, final allocation: dev 44.6 → **31.0 MB (−30%)**, held-out 24.2 → **17.9 MB (−26%)**. Net write amplification 1.34 → 1.27. Tests: upgrade warm by the 3rd pass in one generation; retention drops dead entries with zero misses after; scoped passes keep entries; gate trims. |
| **Resemblance index.** Counting sort on adaptive top bits (about 4 postings per bucket), parallel hash and content arrays, and branch-light searches. It replaces one comparison sort of all postings and closure binary searches (F10-007). | 3,073 contents: unchanged pass **3.71 → 1.84 CPU-s**, incremental 3.68 → 1.87 (with the price memo). |
| **Block verification.** Shortlists of a block of targets (≤64 MiB) are verified base-major, and the base-index cache is LRU. Before, it was FIFO: 370 index builds for 39 bases. | Cold plan of the S3 workload: candidate generation **62.6 → 50.5 s**, verification 21.9 → 11.5 s, no memory increase. `TestDF28WarmVerifyExact` covers block sizes 1 B / 300 KiB / 64 MiB, cache cold, warm and off. |
| **Audit F12-001** verified-price memo across passes; **F12-002** Close releases the remote client; **F12-004** cache fds bounded (256) | Scoped slice reads 9.27 → 2.55 MB (3,073 contents); F12 tests. |
| **Audit F14-001 (CRITICAL)**: remote collect refuses unless the store's reachability scan is OK. | Reproduced on the live head first: 1 and 6 live bodies deleted. Fixed. |

Lifecycle optimize CPU: dev 93.2 → 85.9 s (0.92x), held-out 50.4 → 46.1 s (0.91x); one sample each.

## Negative and limiting results

- **Live plan-cache bytes are inherent.** 89% of the live cache is delta options (22 of 24.9 MB dev). Those are
  5.4M COPY spans that exact read pricing walks. Columnar and diagonal-relative coding saves only 10–17%, so it was
  not adopted. Dropping spans would change plans. Cache size is the operator's CPU-for-disk trade (`ZEROS3_PLAN_CACHE`).
- A larger base-index budget (128 MiB) adds only 3 s more; the budget stays at 48 MiB.
- Scoped slices in recompressed stores are already cheap (0.18 s). F12-001 pays off on raw-packed stores (F12: 7x).
- The DF27 CPU rule (bounded vs eager) was not re-run: both paths got cheaper by the same fixed costs.

## Qualification

See [raw/qualification.txt](raw/qualification.txt). Final engine `zeros3.go` sha256 `29d18e9b…`. Final lanes
ran on `d0e50d5` (`cae06614…`), which differs only in the below-floor trim path (F14-002) that no lane reaches.

## Handoffs (prioritized)

1. **Cold optimize CPU** (100x restic): parallel candidate generation (planning is single-threaded, 4 vCPU idle),
   a cheaper first-pass encoder screen, the apply phase (~60% of CLI wall).
2. **Delta read tail** after maintenance (whole p99 70–83 ms): price whole-object p99 in the default profile.
3. Audit open items: F8-002 (copy identity / bucket versioning), F8-004..007 remote lifecycle, F9-003 LZRC
   frame mode (−5…−18% delta bytes, format fence), F10-003/005, F12-003/005/006/007/008.
4. Real-cloud, real-media and power-loss validation; stores above ~350 MB logical.

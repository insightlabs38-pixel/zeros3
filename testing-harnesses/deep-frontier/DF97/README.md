# DF97 · Verification and integrity execution frontier (pair-2 integrator)

**Baseline:** research/next e2a62797 (DF95_DF96_INTEGRATED), shared with DF98. Host: 4 vCPU, 15 GiB, Go 1.27.0, no PMU.
Lab: `code/zeros3_df97lab_test.go.txt` (tag `df97lab`; phases, body census, plan peaks, pool peaks), `code/ab.sh` +
`absum.py` (fresh process per run, arms rotated, A/A), `code/remote.sh` (DF55/DF80 loopback S3 + netproxy shaper).
Stores: dev hist (30 versions of zeros3.go), py (python3.12 stdlib), big (6 × 34 MB); held out histc (scripts history),
pyc (python 3.11/3.13 trees), many (100k small objects); `-a` = after deep AuthorityOptimize (archive, depth/bases 4).
DF95/96 changed no verify budget: verifyReuseBudget still min(64 MiB, GOMEMLIMIT/8).

## Cost map (raw/costmap-phases-base.txt, costmap-many.txt, remote-ab.jsonl)
- Plain stores: deep verify is 0.04–0.28 CPU-s. The whole-object re-read is 60–70% (hist 0.19 of 0.27 s) and is required
  by the freshness contract. Shallow is the scan alone.
- many (100k objects): 1.1 CPU-s, all in the scan. One pread per record is ~20% of samples (80k records) and SHA-256 is
  another 20%. The whole pass has nothing to hash.
- **Authority stores: body proofs dominate.** hist-a: 1.34 of 1.40 CPU-s, 85% of it LZRC delta-frame decode.
  - Each body had its own context, so every dependent decoded its bases' frames again: 2108 decodes for 481 distinct
    frames (depth-4 chains, raw/bodies-census-base.txt).
- Windowed bodies (big-a, >32 MiB): SHA-256 bound and necessary. Decoded windows were not repeated.
- **Remote, 80 ms / 1 Gbit.** With 8 MiB caches, hist fetches 122 MB in 457 GETs (2× its 61 MB of packs) and takes
  7.6 s; with default caches, 1.9 s and 91 GETs.
  - The second fetch is the freshness re-read: the cache cannot hold the scan's pages.
  - The GET count is the issue order: a share-group of 30 versions advances in logical lockstep, so each plan window
    reads one short run in every pack.

## Retained changes (zeros3.go)
1. **Shared decoded frames in deep body proofs.** `authPiecePool.loadFrame` keeps the delta frame programs this pass
   decoded, in the same byte budget and LRU as the pass's verified pieces.
   - Concurrent readers of a frame wait for one decode; a failed decode is never kept.
   - Frames give way to pieces once they hold more than half of the pool. With a fixed split, a 4 MiB pool of frames
     read 9× the bytes.
   - A program is a pure function of pieces read and digest-checked in this pass. Every body is still reconstructed and
     SHA-256-checked by its own proof.
   - No serving cache (pc/cc), memo or previous pass is consulted.
2. **Dependency-ordered body proofs** (`bodyProofOrder`). A body follows its last live base, depth first, so base frames
   and pieces are still in the pool. Missing records and non-live bases do not block it; cycles are still visited.
   Findings keep rr.AuthLive order.
3. **Remote batches in the whole-object pass** (`wholeRemoteBatches`). Only for share-groups that read offloaded packs:
   such a group is split into batches of `workers` members in the physical order of their first chunks. Each batch
   advances in lockstep. Local groups keep the plan unchanged. Hook timing is unchanged: a hook fires at the member's
   first read.

## Results (raw/ab-final.summary.txt: medians of 3 interleaved reps; A/A 0.84–1.08; issue digests equal)
| store | CPU-s base → DF97 | wall | peak RSS |
|---|---|---|---|
| hist-a (dev) | 1.43 → **0.34 (0.24×)** | 0.39 → 0.11 s | 67 → 57 MiB |
| histc-a (held out) | 0.18 → 0.14 (0.81×) | 0.056 → 0.049 | 49 → 52 MiB |
| pyc-a, big-a, plain stores, many | within A/A | within A/A | within A/A (pyc-a +3 MiB) |

- Remote hist-a: 1.42 → 1.12 s wall, user CPU 1.40 → 0.31 s (equal GETs and bytes).
- Remote hist, 8 MiB caches (raw/remote-order.jsonl, 4 runs each): 7.55 → 4.9 s wall (−35%), 459 → 255 GETs (−45%),
  bytes +1%. With default caches: 1.9 s / 91 GETs both.
- Under a small budget (8 MiB reuse budget, raw/bodies-budget-sweep.txt), hist-a takes 1.44 → 0.41 CPU-s but reads
  3.8 → 21 MB: decoded frames take room that chunks held.

## Rejected / measured negatives
- **Body order without dependencies** (frame pool alone, raw/bodies-order-ablation.txt): ~10% less CPU at the default
  budget on hist-a, but at 8 MiB 0.57 vs 0.47 CPU-s, pyc-a reads 12.3 vs 6.8 MB, and +5 MiB peak. Dependency order kept.
- **Member-sequential remote order:** 4.4 s / 228 GETs, but serial hashing. Locally it cost +40–160% wall and +22 MiB
  peak if applied everywhere.
- **Batches everywhere:** local wall unchanged but +23 MiB plan keeps on hist. Remote groups only.
- **One-pass deep verify (DF80 lead):** rejected. Hashing during the pack stream would drop the independent re-read that
  catches a copy rotting after the scan (TestP3_/TestDF87WholeDamageAfterScan/TestDF88WholeDamageBetweenReads). That
  re-read is the whole pass's cost (hist 0.19 CPU-s; remote small cache: the second 61 MB).
- **Batched chunk reads:** rejected. TestP3_DeepVerifyFindsCorruptionDuringScan requires a record to be read at its own
  check. The measured price of one read per record is ~3 µs/record of syscalls (~20% on many).
- **Adaptive pool/keep budgets:** no payoff measured.
  - Belady keeps peak at 0–15 MB under a 64 MiB budget (raw/peaks.txt).
  - Body-pool peaks of 8–17 MiB of a 32 MiB cap match what the budget sweep shows each store needs.
  - Byte gate and windowed serialization unchanged: big-a has 3 bodies.
- DF80 seeded-page admission and remote scheduling belong to DF98: no remote transport or cache code changed. DF97
  uses only remoteStore.prefetch as before.

## Literature
- Douglis et al., FAST'17. Physical (container-order) enumeration replaces random logical I/O but is "not uniformly
  faster" until phase-optimized. Same here: physical order wins remotely and loses locally, so it is applied by layout.
  Per-level checksums keep correctness: a verified chunk is the only unit we reuse.
- perf-book §2.1 (noise: interleaved A/A), §8.3 (allocation: frame sharing cut body-phase allocation 252 → 77 MB),
  §9.1 (dependency chains: deep delta chains serialize decode; sharing breaks the repeat, not the chain), §13.2/13.4
  (Amdahl/dynamic partitioning: dependency order costs some parallelism at the default budget).

## Tests and qualification
New: zeros3_df97_test.go.
- TestDF97BodiesSharedFramesEqualIncumbent: depth-4 history; damage none, delta-base chunk, delta-base record; budgets
  0/256 KiB/3 MiB/64 MiB × workers 1/4/8; fewer decodes; pool ≤ cap.
- TestDF97BodyProofOrder, TestDF97FramePool (single flight, failure not kept, cap).
- TestDF97WholeRemoteBatchesEqualIncumbent: offloaded packs, healthy/logical/payload damage, budgets × workers 1/2/4.
- Mutants killed: keeping failed decodes; mis-keyed frames (hangs the incumbent comparison).
- Focused regression (raw/regression-selection.txt): native 153 pass / 22 skip / 0 fail.
- Retire-all: 153 / 21 / 1. The one failure was TestDF97BodiesSharedFramesEqualIncumbent's fixture precondition (no
  delta chains when objects commit as pins). It now skips there like DF87's. The rerun after the fix is in
  raw/regression-retire-all-df97-after-fix.txt; the retire-all regression receipt predates it.
- Targeted race (DF97, DF87 bodies, DF88 body/whole): clean (raw/race-df97.txt). gofmt, vet, toc_check (55/55, 40/40)
  and TestDF45ProducerIdentity (rgProducerSource regenerated; sums unchanged) pass.
- Integration (raw/integration-*, combined tree 9ab97cc35, each lane once): combined affected regression 218/27/0 native
  and retire-all; validate.sh fast and authority pass except TestDF92LooseInventoryConcurrentPublish, a pre-existing load
  flake (0/40 isolated on both trees; loaded 97/240 integrated vs 108/240 baseline). See STATE.md. Not run, by policy: authority-race,
  broad race, root.

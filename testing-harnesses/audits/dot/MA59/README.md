# MA59: Candidate generation, recovery and cache lifetimes

**Verdict: EFFECTIVE.** Exact closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 91,193–92,272. Three independent changes and their composition were qualified: transient read recovery, whole-set sketch refinement reuse, and metadata writer reuse. No on-disk format change.

## Two missed recovery paths

In ordinary parallel and sparse planning, a temporarily unavailable target made one later candidate look conclusively empty. With one legitimate cached hit, stock incorrectly skipped one viable pair after recovery. [The fix](patches/recovery.patch) leaves incomplete work uncached, without discarding a prior valid hit or counting the one read failure twice. Four native cases (regular/sparse × one/four workers) matched the healthy candidate graph after retry. This was a planning omission, not lost or corrupted data.

## Warm sketch refinement on native stores

Whole-set reuse binds ordered base digests and lengths, local exact policy, and previously present delta digests that can suppress duplicates. It does not change work accounting in bounded/online passes and never replaces record publication proof.
| Fixture | Generation median | Allocated during generation | Encodes |
| --- | ---: | ---: | ---: |
| text-wide | 4256.1 → 58.2 ms | 2070.3 → 60.9 MB | 6,062 → 0 |
| binary-wide | 1887.4 → 64.9 ms | 2406.4 → 68.4 MB | 6,720 → 0 |
| ladder-wide | 6046.8 → 77.5 ms | 2821.8 → 79.5 MB | 8,062 → 0 |

3 alternating matched pairs per family. Complete cold, warm and budgeted graph hashes agreed; cold and budgeted encode counts/work/deferrals agreed. The refinement patch adds a cold cache write per candidate set; its main benefit is reopening and repeat work, not the first exploration. A warmed dry plan and cache-disabled plan published the same 20 records; bytes, ranges and verification matched after reopening. The composed text lane also retained the exact warm and bounded graphs.

## Cold cache writer

Reusing the compressor cut native cold region-generation allocation on text-wide from 6.28 to 3.68 GiB (5302.3 → 4982.0 ms median; paired ratio 0.98, range 0.94–1.03). The allocation win is clear; the whole cold-generation elapsed difference is not. The same 6,591 encodes and complete graph were produced. The isolated 8,000-byte write allocated 816 → 2.4 kB per operation. Fresh and reset writers emitted identical validated payloads across 54 controls. This reuses scratch, not compressed or decoded content.

## Other decisions

- Retain per-candidate window trimming. With 34 MiB inputs and two bases, process peak RSS was 250 MiB stock, 351 MiB when trimming once per target, and 410 MiB without forced trimming. End RSS was 65, 32, and 401 MiB respectively. Windows were identical; no timing advantage justified raising memory.
- Pass-local ordered multi-base reuse is a weak lead on this panel (0/277 text, 26/276 binary, 3/352 ladder repeats before eviction). Existing single-base caching still rebuilds ~44% of anchors, a stronger measured next question.
- Opt-in compiled candidates ran the same 30 trials with a nominal 1-byte budget or no budget. The feature path deferred four of five objects correctly. No quick gate was selected because compiled results are not resumable and naive deferral can starve later work.

See [reproduction](REPRODUCE.md), [method](METHOD.md), [combined patch](patches/composed.patch) and [next research](NEXT.md). Focused DF24/DF32/DF3 tests, targeted race run, vet and standalone build passed. Generated benchmark inputs and cumulative allocation are not representative workload percentiles or production memory maxima.

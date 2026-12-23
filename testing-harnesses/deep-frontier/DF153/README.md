# DF153: proofs that share their bases, and optimizer work nobody needed
Baseline research/next 3286e72a (DF148-DF151, engine 41fabe8c). Contributor slot 2; DF155 integrates and qualifies. Engine measured and tested: blob
309be2e3; the final one differs from it in the source map comment only (STATE.md). Host: 4 vCPU, 15 GiB, Go 1.27.5.
No format, stored byte, plan, setting or request changes. **Outcome: the same plans for 0.88x the CPU on held-out histories; proofs of records over one base
cost 1.0-2.9 ms per MB instead of 3-37 (Rollup 7.8 instead of 11); imports into a peer that holds the bases down to 0.21x.**

## Cost map of the pin (raw/dev.txt)
- **Proofs** are 1-6% of a life cycle on most histories and 20% on MDN's browser data. There one proof decoded its 20 MB base 10 to 33 times: blocks of a JSON
  catalogue move, and a proof kept 2 MiB of chunks. Elsewhere a proof reads its base once or twice, and the next dependent reads it again.
- **Search**: the exhaustive step priced the reads of a combination before asking whether it is one. A over B over A was walked to the depth limit, COPY by COPY:
  3.0 of the 7.8 s of the Rollup addon, 0.85 s on MDN.
- **Ranking**: 17% on 48 Vue releases, one binary search per fingerprint and shortlisted base.
- **Indexes and sources**: since DF125 plans at one locality, the second pass of `warmVerify` had nothing to match, yet it read and indexed every base again (Vue 618 index
  builds for 398 bases). `apply` read from the store what the pass still held in memory.

## What changed (zeros3.go)
1. **`authProofSet`**: the proofs of one operation share chunks they read from the store and checked, and programs decoded from them. Used by `apply`, closure and
   batch imports, migration and rebase; a single proof is a set of its own. It reuses deep verify's pool (DF87, DF97).
2. `oracle`: storage, then feasibility, then reads. 3. `rsIndex.rank`: one walk of a fingerprint's holders. 4. `warmPass` and `memOptsPar` read and index on demand; a
   shortlist key is made once. 5. `encodeBlob` takes sources from the planner's cache; the envelope must still match the planned digest.

## Invariants (for DF155)
- **Shared:** content-addressed chunks this set read back from the store, and programs keyed by `authProgIdentity` (content, size, pieces, decoder version). Deep verify's key was
  record digest and generation, which two unpublished candidates of one content share; both use the new key now.
- **Never shared:** any conclusion. Each record is serialized, parsed and resolved, its whole output produced and compared with its own digest. Nothing
  from an encoder, planner or serving cache gets in; a candidate's own chunks are read back before they count.
- A held chunk is used only while the store still has it. Damage that appears after the set read a chunk is not seen until the next reader, as within one proof before.
- Probes share chunks but not programs: a program would hide the chunks it came from, and admission gates price those.
- Bounds: 32 MiB per set, 64 MiB for all sets of a process (both less under GOMEMLIMIT). Without room a proof decodes again and waits for nobody. `close` returns the memory;
  a batch import holds it as long as its request.

## Results
**Held-out** (code/HOLDOUT.md, fixed before its fetch, nothing changed after it; three interleaved rounds; raw/holdout.txt). Plans, forms and shapes were equal in every epoch of
all 126 life cycles. Peak RSS level (0.90-1.02x).

| CPU, new/pin (A/A 0.95-1.04, mean 1.00) | versions kept | last 3 kept |
|---|---|---|
| Octokit JSON, TypeScript | **0.75, 0.80** | **0.77, 0.84** |
| mdi JSON, Babel, three.js | **0.85, 0.87, 0.89** | **0.88, 0.83, 0.92** |
| swc addon, NumPy wheels (controls) | 0.99, 0.94 | 0.93, 1.02 |

Development: Rollup 0.49, MDN 0.70, Vue 0.81-0.85, Next.js 0.83, OUI 0.86.

| all delta records of a store, ms CPU per MB of output (raw/proofs.txt) | pin | alone | one set | allocated, MB |
|---|---|---|---|---|
| Octokit / MDN | 35 / 37 | 3.9 / 2.9 | **1.2 / 1.4** | 2718 to 35 / 2171 to 32 |
| TypeScript / OUI (39 records) | 13 / 6.8 | 4.1 / 4.7 | **1.2 / 1.0** | 451 to 23 / 617 to 34 |
| Babel, mdi, three.js, Vue, Next.js | 3.4-4.4 | 2.7-4.5 | **1.3-2.4** | 0.2-0.5x |
| one record (NumPy) | 3.0 | 3.1 | 2.9 | level |

About 0.7 ms of that is the output's own SHA-256, which nothing here saves.

**Imports** (a peer's keys move to the next version; both ends' CPU; raw/import.txt): MDN **0.21x**, Octokit **0.27x**, TypeScript **0.62x**, OUI **0.82x**, Babel, mdi, three.js, Vue and Next.js 0.93-0.98x
(A/A 0.95-1.06). A peer without the bases is sent chunks: no closure, no change.

## Measured and not kept
- **DF127's window executor for proofs.** 5x better than the pin on MDN, but slower than a set wherever the set holds the base, and 1.6x slower than the pin on small files. It wins (1.5-2x)
  only when a memory limit makes the set smaller than one base, where the set alone is still about 3x better than the pin.
- **Merging COPY ranges before pricing whole reads.** The union has 95% of the ranges on native code; the time was in cycles.
- A replication lab without bases at the peer: it never imported a closure, and is no evidence for imports.

## Limits
- One host. Histories of a few MB with small edits gain mainly in planning. A base above the set's 32 MiB is decoded again as before.
- Still repeated: OUI's import indexes 58 bases 85 times, because targets are verified in blocks of 64 MB. Declared sources (DF133, DF136) generate their base and gain nothing.
- Migration and rebase use the set but were tested, not measured.

## Tests (raw/tests.txt, raw/defects.txt). No fast, authority or other blanket gate was run
- zeros3_df153_test.go: 6 tests, 3.4 s. Forged candidates in a warm set, lost and damaged chunks, exhausted budgets, concurrent sets; ranking and search against
  their earlier code. All nine planted defects are caught.
- Named neighbours, about a minute per mode: 110 pass normal, 107 retire-all, 1 skip each (an opt-in scale test), 0 fail. Race on the shared state: 9 pass. No fixture or assertion changed.

## Handoff
- `s.newAuthProofSet()`, `prove(ctx, rec, pins, probes, output)`, `close()`. New code that proves several records (DF152's joint applies, DF154's histories) should pass one set along.
- `importAuthorityClosure` and `importAuthorityItem` take the set as a new last argument (nil: their own, closure only).
- Likely conflicts with DF152: `oracle`, `objectiveBelow` (split into `storageCost`), `warmPass`, `memOptsPar`. Keep feasibility before `objectiveBelow`.
- No feature, magic or codec allocated. Regenerate the source map (`z4/c1/srcmap.py`) and producer sums on the combined tree; the plan cache is rebuilt once.
- Labs: code/, run as files of the root with tag `df129lab` beside DF129's and DF138's (mklab.py).

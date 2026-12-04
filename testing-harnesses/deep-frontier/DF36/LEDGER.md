# DF36 ledger

## Start and reconciliation (2026-12-04)
- Claim `1e9be69` (token e2068b1d..., 45 min lease, heartbeats). DF35 closed `fc57e7b` (DF35_PARTIAL). Baseline =
  DF35 engine `zeros3.go` fa8c935a. Main unchanged at `2ac9cab`. Go 1.27.0 (go.mod); harness module go1.25.0.
- Q1 contract read: `qualification/Q1/NEXT_DF_QUALIFICATION.md`; DF35 `raw/qualification.txt` (2,168 tests, one L-20 ack).
- Audit pins (read only): `audit/dot` `e00c7d41` (LR20 active; MA1-MA30, LR1-LR19 indexed), `audit/df-f7-f14`
  `4e8644d3` (F19 closed NEGATIVE_WITH_EVIDENCE; F18 queue).
- Never integrated before DF36: every Dot read-path patch (MA2-MA6, MA8, MA20-MA23, MA30); DF32/34/35 marked them
  not applicable to their scope. F15 dictionary window pool (Duet N5) is already in the engine (`packDictValue.wins`).
- Ambient AWS credentials exist on this host. The T1 runner withholds them; every DF36 benchmark process ran with
  them unset (`env -u`), against local httptest endpoints only.

## Hypotheses (ranked after attribution, raw/attribution.txt)
1. Authority-served reads (contents an `authority optimize` rewrote) cost far more than CDC reads for the same
   bytes. Measured: warm 4 KiB range 120-150 us CPU and 313 KB / 186 allocations per read vs 15-20 us and 10 KB on
   the CDC copy of the same store. Cause found: `authObjReader.next` allocates a 256 KiB piece for any request,
   `authOpenReader` copies the first piece again, and the record is loaded and parsed twice. **Adopted.**
2. Per-request digest hex decoding (`newServedManifest` of every internal and history read, manifest-cache misses):
   100+ allocations per read for a 100-chunk object. Dot MA1-001. **Adopted.**
3. Cold whole reads are LZRC-decode bound (94% of CPU in `lzrcDecode`/`rcDec`; 45-90 MB/s per core). The decoder
   is already branchless; Dot MA6-002/MA5-003 overlap-copy patches were neutral on authentic data (raw/copy-ab.txt).
   **Refuted for these corpora; not adopted.**
4. Small-object signed traffic: the engine handler is 12-30% of in-process request CPU; SigV4 about half of it.
   Signing-key caching would save a few us per request. **Deferred** (IDEAS I3).
5. Remote at 20 ms / 200 Mbit: sparse 4 KiB reads fetch 1.0-1.1x the requested bytes on current-head stores
   (DF23's overfetch regressions are gone on DF33-35 formats); history ranges 2.6x. **No change; measured.**
6. Locator runs only exist above 2^20 resident records; on the request path only hits matter. MA3-001 is exact and
   cheap. **Adopted without a scale claim**; LR3 routing deferred (needs run pressure the panel never reaches).

## Dispositions (audit patches and findings)
| item | disposition | evidence |
|---|---|---|
| Dot MA1-001 digest decode | adopt (exact patch) | `TestDF36DecodeHexSHA256Parity` (differential incl. error text, 0 allocs) |
| Dot MA3-001 span reuse | adopt (exact patch) | existing DF21/locator suites (focused run 400/400) |
| Dot MA30-001 length on cached hits (MEDIUM) | adopt (exact patch) | `TestDF36RepCachedHitLength`; mutant killed |
| Dot MA30-002 prefetch accounting (MEDIUM) | adopt (exact patch) | `TestDF36PrefetchChargesResidentBytes`; mutant killed |
| Dot MA5-003, MA6-002 overlap copy | refuted on workload | raw/copy-ab.txt: whole-read CPU within noise on 4 stores |
| Dot MA6-001 LZRC find scratch | not applicable | encoder; patch no longer applies |
| Dot MA2-001 slab scan, MA3-002, MA4-*, MA9-001 | defer | open/scan paths; no workload-scale reopen measured here |
| Dot MA8-001 binary projection | defer | binary manifests remain opt-in (DF35) |
| Dot MA20-*, MA23-* remote/bulk scratch | defer | remote panel shows no request-path cost to attribute to them |
| Dot MA21-003 chunk offer clone | not applicable | default chunks never exceed a shard |
| Dot LR3 run routing, LR4 cache policy | defer / refuted (LR4) | no run pressure in panel; LR4 regressions stand |
| Dot MA30-003..009 virtual/CAR/SQLite | defer | representation-specific, not on measured paths |
| Duet D7 history read amplification | partial | authority history ranges benefit from (1); decoded-base cache deferred (IDEAS I2) |
| Duet D10 / F13-005 authenticated prefix fetch | defer | remote sparse reads already ~1.0x requested bytes; design note IDEAS I4 |
| Duet N1 / F8-002 store-copy retention (HIGH) | owner decision, untouched | no deletion or retention change in DF36 |

## Milestones
- `4d3df7a5` engine + tests + panel harness. Focused normal subset (DF36, DF19, DF21-23, DF29, DF31, DF33, DF35,
  Auth*, Rep*, Loc*): 441 tests, 400 pass, 41 policy skips, 0 fail. `validate.sh fast` PASS.
- Mutants: revert MA30-001, MA30-002, piece-buffer sizing, any-SHA record reuse: each fails a DF36 test.
- `707a5a48` FROZEN.md before the holdout measurement.
- Holdout (FROZEN.md rules, applied once; raw/holdout-rules.txt, hold-engine-ab.txt, hold-panel.jsonl.gz):
  R1 PASS (both signed panels exact, verify -deep clean on 28 lanes). R2 FAIL: h-ver-opt 4 KiB CPU 0.13x, alloc
  0.04x; h-bin-opt 0.98x / 0.79x (its contents are XD delta frames, re-decoded per request). R3 FAIL as written on 8
  cells, all of 1-6 us reads or small-n whole reads; aggregate 0.934x PASS. R4 FAIL as written: range4k-cold 1.09x,
  range64k-cold 1.07x, range64k-warm 1.06x summed CPU; remote GETs and bytes identical in every workload.
- Post-holdout investigation (labeled, not a re-test of the rules):
  - h-src-hot whole 4.33x: 40-read cell where one 600 KB allocation dominates; at 400 reads candidate <= incumbent
    (both orders). Not a regression.
  - R4: rerunning the worst cells alternated with the incumbent first gave candidate 1.18x
    (raw/posthold-order-incfirst.jsonl); with the candidate first the incumbent is the slower one in 7 of 8 cells
    (raw/posthold-order-candfirst.jsonl). The gap follows position in the pair, not the engine; no DF36 change
    touches the cold/remote CDC range path except the faster digest decode.
  - h-bin-opt attribution (raw/attribution.txt): handed off as IDEAS I0 rather than built after the holdout.
- `d34588c5` sources frozen (engine d3a40751..., DF36 tests 81a111bd...). Fuzz receipts raw/fuzz.txt.
- Race lane on d34588c5 found a pre-existing data race (authLoad read of `s.auth.ag.last` without the log lock;
  reproduced on the DF35 engine). Fixed in `575197e0` (`agHasGroups`); root-qualify and race rerun for the new identity.
- Final gates on 575197e0: strict root suite PASS (2,174 / 1,930 pass / 244 policy skips / 0 failing, no ack), race
  430 / 390 / 40 / 0, fuzz x2, mutants 4/4, reproducible stdlib build, DF35 binary verifies DF36 stores.
- Close: audit/dot e00c7d41 and audit/df-f7-f14 4e8644d3 unchanged since the start; main 2ac9cab unchanged.

## Handoff (DF37)
- Read cost calibration (4 vCPU, warm, engine only): CDC range 15-20 us; authority pin/delta range 40-50 us;
  authority XD-frame range ~280 us (frame re-decode, IDEAS I0); cold whole 11-22 ms CPU per MB (LZRC); hot whole
  2-4 ms per MB. Remote 20 ms/200 Mbit: sparse range ~1 RTT, ~1.0x bytes; history ranges 2.6x bytes.
- Cache/memory interfaces unchanged: chunk cache, manifest cache (30 s revalidation), request-local authority
  pieces (authPieceCacheBytes) and frames (16 + authServedFrameBytes). A shared frame cache (I0) needs a store-wide
  budget and must never serve as publication or durability proof.
- No index format or placement-generation change; maintenance interference not measured beyond the existing
  lifecycle tests.

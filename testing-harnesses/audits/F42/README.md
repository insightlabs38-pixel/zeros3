# F42: generative representation feasibility and discovery

Pin: `research/next` aad58753eed8bee18da5e77d9fccb7a55d18a853 (qualified tree ee9a1a71b). Host: 4 vCPU Xeon (SHA-NI,
AVX-512), 15 GiB, Go 1.27.5, Python 3.13, NumPy 2.5.3. Frozen spec: `FROZEN.md` (commit ea87a3841, before any
held-out or scored run). Everything after ea87a3841 is post-freeze and labelled as such.

## Verdict

- Deterministic generated data is a real but narrow missing workload. The pin has no representation that stores a
  PRNG stream below about 100.6% of its size, and its optimizer applied nothing to any of the 11 generated objects
  under the mixed, hot or archive profiles. Where a producer recipe is known, a 16-92 byte recipe replaces the whole
  object. Whether production tenants hold such data at volume is unconfirmed: the evidence is the repository's own
  fixtures (77 Python files seed `random.Random`, 45 call `randbytes`, NumPy and Go generators in harnesses) and DF25.
- **Explicit native recipe (provenance-first create or adopt): justified** for large objects (>= 1 MiB) from
  counter or jumpable generators (SplitMix64, PCG64, Philox) and for sequential MT19937 with checkpoints. A
  disposable native prototype (`patches/f42-gensrc.patch`, rep kind 19, feature `gensrc-v1`) serves exact whole
  and ranged GETs across reopen, passes `verify -deep`, reclaims the chunks and is refused by the old binary.
- **Automatic structural recognition (lane 3): worthwhile only for numerical ramps** (arange, linspace, integer
  ramps; 66-68% of logical size avoided at 8 MiB) and modestly for record tables (4.7%). Not for constant or
  periodic data, which CDC already stores in under 185 KB.
- **Automatic generator discovery: not worthwhile.** Without a hint it is a seed search. With a catalog and a
  producer-supplied hint (lane 2) it is exact (26/26, 0 false accepts) but each decline generates 64 MiB and costs
  about 0.33 s, 46-88x the SHA-256 time of a 4-8 MiB object. It belongs behind provenance, never in a default optimizer pass.
- **Opaque:** crypto streams, urandom, compressed, encrypted, real float arrays, parquet, source history, unseen
  generator families (Go PCG-DXSM and ChaCha8, NumPy SFC64 and MT19937, xoshiro256**), DF110 `c-rand` (no
  recorded producer). High entropy never proves generator identity; lane 3 only labels declines with it.

## Cost map of the pin (what a generated object costs today)

| Path | Mechanism at the pin | Measured on generated objects (`raw/native/summary.txt`) |
|---|---|---|
| PUT | FastCDC-style chunks into packs, per-record deflate | 64 MiB Philox: 145 ms, 418 ms CPU, 67.3 MB allocated |
| Optimize | `AuthorityOptimize` over rep kinds 1-18 (format containers, gzip/zstd, model, bit patch, splice, deflate translate) | `applied=0` on all 11 objects, all three profiles |
| Store floor | FORMAT, journal, manifests, segments, 4 KiB blocks | empty store 40,960 B; one 100-byte object after maintenance 102,400 B |
| Realized size | CDC dedup + pack deflate | random 100.6-121%; const 0.3%; periodic 2.2%; records 6.1%; int/float ramps 68-69% |
| Ceiling | recipe | 16-92 B recipe + 214-4,227 B authority record |
| Whole GET | reconstruct + length/SHA check | 64 MiB: 34 ms (CDC) |
| Range GET | `repRangeReader`, no object digest | 4 KiB: 92-425 us (CDC) |

Algorithmic ceiling (bytes of recipe) and realized storage (a single-object store) differ by the store floor: the
gen arm settles at 118,784-151,552 B, about 16-49 KiB above the 102,400 B one-object baseline, almost all 4 KiB
block granularity of the rep body, record, manifest and journal.

## Recipe and source design (ZG42)

`"ZG42" | ver 1 | op | flags | size uvarint | off uvarint | params`, bounded and typed (`code/lab/gen.go`). Ops:
Const, Period (<= MaxPattern), IRamp (width 1/2/4/8, LE/BE, wrap), FRamp (f32/f64, computed in the element type
with every step rounded, matching NumPy `arange`), Record (fixed length, up to 8 counter fields), Philox4x32-10,
Philox4x64-10, SplitMix64, PCG64 XSL-RR (O(log n) jump-ahead), MT19937 (CPython `init_by_array`, `PyTail` flag
for the `randbytes` tail shift). `Off` makes excerpts at unknown alignment one recipe. Exactness: Random123 KATs
(12 vectors), CPython and NumPy oracles including NumPy SeedSequence to PCG64 for three seeds, ranges equal to
whole generation at every boundary (`gen_test.go`).

Forward source (`raw/forward-bench.tsv`, 5 interleaved reps, philox64 A/A pair; medians):

| Source | seq 64 MiB MB/s | 4 x 16 MiB parallel MB/s | cold 4 KiB at 2^0 / 2^40 (us) |
|---|---|---|---|
| SHA-256 (comparator) | 1272 | - | - |
| const / periodic / records | 1710 / 7244 / 3282 | 4027 / 24227 / 11522 | 4.9 / 3.0, 2.2 / 0.3, 6.0 / 2.9 |
| iramp8 / framp64 | 1457 / 1349 | 4229 / 4814 | 15.8 / 4.2, 6.2 / 3.7 |
| splitmix / pcg64 | 1566 / 1347 | 4286 / 3761 | 18.4 / 5.0, 5.6 / 2.9 |
| philox64 (A/A) / philox32 | 647 (662) / 227 | 2216 (2101) / 831 | 16.8 / 8.2 (18.5 / 6.9), 28.2 / 20.3 |
| mt19937 / with checkpoints every 64K words | 341 / 387 | - / 418 | 31 us at 2^0, 2.6 ms at 2^20, 1.84 s at 2^30 (linear); back-seek after checkpoints 130 us vs 1.92 s |

MT checkpoints cost 10.2 MB per GiB of stream (about 1%). Peak RSS of the whole held-out recognition run is
11 MiB (`raw/held.peak-rss.txt`).

## Recognition (held-out, frozen code; `raw/held.lanes.tsv`, `raw/held.check.txt`)

93 objects, 341 MB, seed 4242, names shuffled; lane 3 never reads the truth file.

| Lane | Coverage | Negatives | Cost |
|---|---|---|---|
| 1 full recipe | 51/51 true recipes accepted | 0/51 wrong recipes, 0/42 claimed recipes on non-generated objects | one exact compare; recipes 11-4,046 B (generators 16-62 B) |
| 2 catalog + hint, 16 MiB window, 64 B probe | 26/26 catalog objects (PCG64 6, Philox 7, Python MT 7, SplitMix 6) | 0 accepts of 16 unseen, 26 negative, 25 non-catalog objects | accept mean 241 ms; decline 315-345 ms mean, 64 MiB generated, 46-88x SHA time at >= 4 MiB |
| 3 bytes only | 25/25 eligible accepted, 0 false nominations | 0 accepts of 26 negatives; 2 unexpected exact accepts (unseen `linspace` f64, byte-exact as FRamp) | decline mean 210-344 us, 18 KB generated; accept mean 2.6 ms |

All 53 adoptions regenerate to the truth SHA-256 after a recipe round trip. H1's decline-overhead clause fails on
two objects: decline on a 4.9 MB source-history file took 22% of its SHA-256 time (frozen run 25%), and an 8 MiB
quadratic record table 13% in the frozen run (9.4% post-freeze). Both are low-entropy objects where the fitters
run deeper before declining. The mean (<= 2 ms) holds.

Post-freeze change (`patches/lab-postfreeze-gen.diff`): the MT cursor now replays the last word when a read starts
on a partly consumed word, instead of restarting from the seed. Performance only. The held-out lanes were rerun
with it: all 330 decisions identical, 53/53 adoptions SHA-exact (`raw/held.postfreeze.*`).

## Native prototype (measured engine, disposable worktree; `patches/f42-gensrc.patch`)

Rep kind 19 `gensrc`: zero members, body = ZG42 recipe + SHA-256 of the first min(size, 64 KiB) generated bytes
(the anchor, which pins this build's generator against drift). Hooks: decoder, range reader, auth rep body,
replay needs, rep floor, FORMAT feature `gensrc-v1` (`unknownFeature` makes older builds refuse), transfer caps.
Lab adoption (`labGenAdopt`): HEAD and size check, stream compare of all stored bytes against the generator plus
SHA-256 against the object digest, CAS the rep body, publish an authority rep record at gen+1, then online
maintenance and compaction reclaim the chunks. Tests: `code/zeros3_f42lab_test.go.txt` (build tag `f42lab`).

14 objects, four single-object stores each (mixed, hot, archive, gen); reads interleaved with a mixed A/A store;
all reads byte-exact (whole, last byte, 1-9 byte word-boundary ranges, 8 x 4 KiB, 1 MiB) across reopen; `verify
-deep` passes on all 56 stores. Medians of 5 reps (`raw/native/run2.log`, `summary.txt`):

| Object | CDC alloc (mixed = hot = archive) | gen alloc | net avoided (share of CDC) | whole GET ms CDC / A/A / gen | 4 KiB range us CDC / gen | adopt CPU ms |
|---|---|---|---|---|---|---|
| philox64 64 MiB | 67,547,136 | 151,552 | 67,395,584 (99.8% of CDC) | 34.0 / 34.3 / 191 | 138 / 107 | 762 |
| splitmix 16 MiB | 17,133,568 | 126,976 | 99.3% | 8.3 / 9.0 / 26.4 | 113 / 70 | 100 |
| pcg64 16 MiB+5 | 17,129,472 | 126,976 | 99.3% | 8.6 / 8.7 / 34.5 | 105 / 89 | 96 |
| philox32 1 MiB+3 | 1,265,664 | 118,784 | 90.6% | 1.9 / 2.0 / 8.5 | 92 / 121 | 22 |
| philox64 4 KiB, MT 100 B | 110,592; 102,400 | 122,880; 118,784 | -12 KiB; -16 KiB | | | |
| const 32 MiB | 114,688 | 122,880 | -8 KiB | 29.2 / 28.9 / 49.2 | 12 / 56 | 155 |
| periodic 4000 B, 8 MiB | 184,320 | 118,784 | 65,536 | 13.3 / 14.8 / 10.4 | 267 / 60 | 39 |
| iramp4 8 MiB | 5,689,344 | 122,880 | 5,566,464 (97.8%) | 16.5 / 15.3 / 16.4 | 425 / 59 | 55 |
| framp32 8 MiB | 5,816,320 | 122,880 | 5,693,440 (97.9%) | 14.5 / 16.4 / 18.9 | 315 / 62 | 141 |
| records 8 MiB | 512,000 | 118,784 | 393,216 (76.8%) | 17.7 / 15.2 / 10.1 | 291 / 61 | 43 |
| DF25 r0 / r1 / r2 (Python MT, 4 MiB) | 4,526,080 each | 118,784 each | 97.4% | 4.8 / 5.0 / 16.9; r1 33.1; r2 48.5 | 65 / 3,171; 9,876; 17,616 | 61; 118; 202 |

gzip -6 / xz -6 for comparison (`raw/native/compress.tsv`): random streams 100.0-100.1%; iramp 34.5% / 6.2%;
framp 26.6% / 3.6%; records 3.5% / 0.43%; periodic 0.6% / 0.02%; const 0.1% / 0.015%.

Old binary on the adopted held-out store (51 adopted, 42 refused wrong recipes, `raw/native/compat.txt`):
`store requires the "gensrc-v1" feature, which this build does not support`, exit 1; patched build OK.
`TestF42Anchor`: a drifted anchor, size mismatch, members or truncated body all fail; ranges match.

Hypotheses: H1 pass except the decline-overhead clause on 1-2 low-entropy objects. H2 pass. H3 pass (ZG42 16-62 B
for generators; the native body adds the 32 B anchor). H4 (a)(b)(c) pass (PCG to 2^40 2.9 us); **H4 (d) fails for
Philox** (647 and 227 MB/s against SHA-256 1272). H5 functional clauses pass; **the >= 99% allocated drop holds only
for >= 16 MiB random objects** (1 MiB: 90.6%; 8 MiB procedural 76.8-97.9%; const none, CDC is already smaller).
H6 pass.

## Admission economics (measured costs, modelled network)

- Bytes: net avoided is the logical size minus about 16-49 KiB for random objects, so the break-even object size is
  about 64 KiB (also the anchor size); below 16 KiB the recipe store is larger. For ramps the gain is 5.6 MB per
  8 MiB; for records 0.39 MB; for const and periodic nothing worth a new path.
- Read CPU: generated whole GETs run at 351 MB/s (Philox64), 487 (PCG64), 636 (SplitMix), 511 (iramp) against about
  2 GB/s for CDC, so each GiB read takes about 2.5 s longer (wall, one stream) for Philox64. Small ranges are cheaper from the
  generator for counter and procedural sources (59-121 us vs 92-425 us). MT ranges cost linear seek from the seed
  (3-18 ms at 4-12 MiB into the stream) unless checkpoints are persisted.
- Modelled remote GET (not measured; no shaped loopback was run): 20 ms RTT + size / bandwidth. For 64 MiB at
  1 Gb/s that is about 557 ms against 191 ms generated; at 10 Gb/s about 74 ms, where generation loses. Ignoring
  RTT, generation wins below its own throughput: about 2.8 Gb/s for Philox64 and 5.1 Gb/s for SplitMix.
- Policy comparison on held-out bytes: provenance-first (lane 1) costs one exact compare (about SHA time) and only
  runs when a recipe is supplied; catalog (lane 2) needs a producer hint and costs 0.33 s per decline;
  screening (lane 3) costs 0.2-0.3 ms per decline (under 10% of SHA time for all but two low-entropy objects);
  always-attempt generator search has no bounded form without a hint.
- Negative cache: key = (object SHA-256, recognizer policy id = ZG42 version + catalog version + lane-3 rule hash),
  value = declined + reason, bounded LRU (about 48 B per entry; 64K entries about 3 MiB). It matters for lane 2
  (0.33 s per decline) and barely for lane 3. Measured profiles do not differ for these objects (`applied=0`
  everywhere), so no new config mode is warranted; the gate is provenance, not a profile.

## Safe product interface (specified, no endpoint built)

1. Create: `PUT` with a generate operation carrying the ZG42 recipe, size and the expected SHA-256. The server
   generates, hashes and publishes only if the digest matches. This is a different API op from compression.
2. Adopt: an optimizer candidate only from lane 1 (recipe in object metadata), lane 2 (catalog + hint) or lane 3
   (structural), always followed by an exact compare of every stored byte and the SHA-256, then publish, then let
   maintenance reclaim. Nothing is retired before the digest binding is published.
3. Gate: FORMAT feature `gensrc-v1`; unknown op or version is a decode error, never a silent fallback (the payload
   is gone, so the only fallback is refusing adoption). Bounds: size, MaxPattern, record fields, MT objects only
   with persisted checkpoints or a size cap.
4. Integrity: whole GETs re-hash. Ranges trust the descriptor chain (record digest, rep body CAS id, recipe, anchor)
   and the build's KATs; there is no per-range proof as CDC chunks have. `verify -deep` regenerates whole objects.

## Thin spots and limitations

- Philox is slower than SHA-256 in portable Go (H4d fails); SIMD would be needed for parity.
- MT19937 random access needs persisted checkpoints (about 1%); the prototype regenerates from the seed.
- Stream stability: NumPy guarantees BitGenerator streams (NEP 19) but `Generator` methods can change across X.Y;
  CPython guarantees only `random()`, not `randbytes`. A recipe must name the producer version; the anchor detects
  drift only in the first 64 KiB.
- Ranges are authenticated by descriptor and anchor only (above).
- Lane 3 record fitter handles LE fields without phase; the two linspace accepts were byte-exact but unplanned.
- Lane 2 finds offsets only inside its 16 MiB window.
- DF25 provenance hazard: `make_inputs.py` writes each file only if missing, so stream positions depend on prior
  directory state; a producer recipe must record actual offsets (verified: r0-r2 match DF25's SHA-256 panel).
- Economics: network figures are a model; no shaped loopback run; tenant prevalence of generated data unmeasured.
- Single host; latencies are medians of 5 reps with an A/A pair whose whole-GET spread reaches about 25% on 4 MiB objects and under 5% on 64 MiB.

## Hand-off to F43

Recipe semantics (`code/lab/gen.go`, ZG42 v1 and its Validate bounds), the source seam (`patches/f42-gensrc.patch`:
`repKindGen = 19`, `genSrcRead`, anchor, `labGenAdopt`), the corpus generator (`code/lab/corpus.py`, seeds 4201
dev and 4242 held, truth files in `raw/`) and the cost receipts above. F43 owns residuals, mixed segmentation and
versioned realization; nothing here counts toward those.

## Reproduce

`code/inventory.sh`; `cd code/lab && go test .`; `python3 corpus.py <dir> held 4242 <heldgen>`; `f42run lanes <dir>
<truth> 16777216`; `f42check ...`; `f42bench 5`. Native: apply `patches/f42-gensrc.patch` to the pin, copy
`code/zeros3_f42lab_test.go.txt` to `zeros3_f42lab_test.go`, `go test -tags f42lab -run 'TestF42(Gen|Corpus|Anchor)'`
with `F42_OUT`, `F42_DF25`, `F42_REPS`, `F42_CORPUS`, `F42_TRUTH`, `F42_KEEP`.

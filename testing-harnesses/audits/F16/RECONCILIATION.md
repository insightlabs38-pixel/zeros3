# F16 reconciliation

Written at the adaptive start, after the first cost-map receipts and before the holdout freeze.

## Baselines
| role | commit | notes |
|---|---|---|
| primary source pin | `89cf2f4` (DF29 close, DF29_EFFECTIVE) | engine tested at `c30620a`; `zeros3.go` blob `3aaf67c` identical at both |
| development state | research/next `2fc2942` (DF30 active, provisional) | not used: no closed receipt |
| main | `2ac9caba60cc050a595cefef7b791aa718803c0e` | unchanged; not used |
| predecessor audit | F15 closed LIMITED at `baf3665` | pin e8e86c5 (DF27); its cold-tier numbers are re-measured here at 89cf2f4 |

Host: 4 vCPU Xeon 2.3 GHz, 15 GiB, shared cloud container, ext4-like overlay disk. All timings are single
samples on a shared host unless a receipt says otherwise.

## What prior work established (and F16 does not redo)
- **F14 D1-D16.** Content identity and proofs retained (D1); feature fences (D2); single-file engine retained
  (D15). Codec levers (D8 XD frame coding, D9 cold block size / prefix fetch), optimizer cost (D10), cost model
  (D11), cache budgets (D6) and plan-cache economics (D5) are already owned by F9-F14 and DF24-DF29.
- **F15.** The cold codec's context (pack dictionary size/selection) is the largest payload lever; a COVER
  dictionary patch and a window-pool patch are candidates; for versions the engine's delta lanes beat every
  context method. Outside the payload, manifests and the journal are ~1.4 MB of npmA's 5.1 MB (F15-005),
  measured but not prototyped. F15 handed "pack-scope context sizing" and metadata coding to F16.
- **DF24-DF29.** Plan cache (disposable, 58% of a store after one pass in DF28), residual copies, ENOSPC
  safety, online optimize scheduler, competitive convergence (store 35% smaller than restic's, CPU ~100x
  restic), LZRC delta frames and parallel block decode. DF28: plans and stored bytes unchanged.

Rejected as redundant for F16: locator variants (DF14/18/21 settled), prefix fetch (F13/F14 D9), optimizer
slicing (F12/D10), dictionary selection as such (F15). F16 reuses F15's dictionary rule as a building block
instead of re-studying it.

## What the F16 cost map measured first (raw/cost-dev.jsonl, raw/engine_cold.txt)
Small-object stores after gc + repack-compress + compact + gc (DEFLATE hot packs):

| family | objects | store | manifests | pack framing | journal | metadata share |
|---|---:|---:|---:|---:|---:|---:|
| npmA v1 | 2,489 | 5,668,890 | 295 B/obj | 181 B/obj | 369 B/obj | 37.1% |
| npmA binary lane (J2 + binary journal + binary manifests) | 2,489 | | 220 B/obj | 181 B/obj | 285 B/obj | 32.4% |
| jsonA v1 | 567 | 1,559,395 | 293 B/obj | 192 B/obj | 401 B/obj | 32.2% |
| jsonA binary lane | 567 | | 218 B/obj | 192 B/obj | 309 B/obj | 27.8% |

Moved to the cold tier by the production `tier rebalance` (LZRC + pack dictionary), the payload shrinks but
the metadata stays: jsonA cold 1,228,800 B of which journal 233,472 and hot manifest packs 221,184 (37%);
npmA cold 5,361,664 B with 1.90 MB of manifests and journal (35%). Namespace open heap is ~383-410 B per
object. Each small object's identity is written about seven times (manifest object SHA, chunk ref, chunk
record header, chunk index entry, manifest record header, manifest index entry, journal manifest SHA).

Conclusion: for small objects the engine's per-object *architecture* (one manifest object, one journal
record, two pack records per version) now costs as much as the codec frontier F15 studied. The opt-in
binary encodings recover only 4-5 points because the structure, not the encoding, is the cost.

## Unknowns at the start
1. How much of the metadata is inherent (what must be durable per version) versus structural duplication.
2. Whether a design without per-object manifests can keep the engine's guarantees (content verification,
   atomic publication, crash recovery, damage refusal, version history, exact reachability for reclaim).
3. Whether grouping small bodies loses the engine's cross-key exact dedup (npm version mirrors).
4. Resident memory and open time at 10^5-10^6 objects (engine namespace is fully resident; corrected below: it is paged).
5. Whether large and versioned objects lose anything (delta lanes, CDC dedup).

## Research questions and hypotheses (with falsifiers)
| id | hypothesis | falsified if |
|---|---|---|
| H1 | per-object metadata, not payload coding, is the largest remaining avoidable cost in small-object stores | an alternative layout at the **same codec and read granularity** is within 10% of the engine |
| H2 | one row per object version (no manifest object, no separate journal record, no per-record framing) costs <= 150 B/object durable metadata | > 300 B/object |
| H3 | a bounded resident index (block index + bloom) needs <= 1/5 of the engine's open heap per object at 2x10^5 objects | > 1/5 |
| H4 | coding small bodies in key-ordered blocks beats per-object coding with the same dictionary by >= 10% bytes at <= 3x GET p50 | < 5% or > 3x |
| H5 | a WAL-first write path writes <= 0.6x the engine's bytes per small PUT | > 0.8x |
| H6 | large and incompressible objects are unchanged (+-3%) because metadata is < 1% there | any > 3% loss |
| H7 | the design keeps exactness under process cuts and damage: no acknowledged write lost, no mixed state, no older version served after damage | any violation |

## Opportunity map (distinct mechanisms)
| id | mechanism | how tested |
|---|---|---|
| M1 | unified object table: namespace, manifest, journal record and locator collapse into one row per version | prototype OT-1 |
| M2 | key-ordered value blocks for small bodies (grouped coding, within-run exact dedup) | OT-1 knob `ValueBlock` |
| M3 | run-scope 32 KiB dictionary (F15's pack rule applied to a run) | OT-1 knob `Dict` |
| M4 | WAL-first ingest with group commit; packing deferred to flush/compaction | OT-1 receipts (write bytes, fsyncs) |
| M5 | bounded resident index (block index + bloom) instead of a fully resident namespace | synthetic 2x10^5 objects |
| M6 | content-defined (prolly/Merkle) namespace tree for snapshots and sync | screened (IDEAS) |
| M7 | remote-first ("bottomless") store: immutable runs and blobs as remote objects, local cache only | screened |
| M8 | cohort/generation layout (objects grouped by write time vs key) | screened via M2 key order vs ingest order |
| M9 | tiered recoding inside compaction (fast codec at flush, LZRC at compaction) | measured indirectly (LZRC flush stalls) |
| M10 | engine delta frames as a blob-layer representation under the object table | screened; ts-js shows the gap |

Chosen deep path: M1+M2+M3+M4+M5 as one working prototype with persisted formats, recovery and damage tests,
compared at matched codec and read granularity against engine v1, the engine binary lane and the engine cold
tier, then confirmed on a frozen holdout.

## Correction (after the 10^6-object run; recorded, not rewritten)
The adaptive start missed the engine's B3 namespace generations (`zeros3.go` section 7a). At 89cf2f4 the
namespace is **not** fully resident: it is an immutable, paged, prefix-compressed table with a sparse key
directory, CRC-verified pages in a 32 MiB cache, and sorted overlays that consolidate into a new generation at
2^18 rows (2^21 during replay); a published generation is bound to the journal prefix by a chained SHA-256.
Consequences:
- The 200,000-object scale point lies below the 2^18-row overlay floor, so it measured the overlay holding the
  whole namespace (352 B/object). At 10^6 objects the engine holds 68 B/object and opens in 476 ms
  (raw/scale1m/). H3's comparison at 2x10^5 therefore measured a configuration, not a growth law.
- M5/F16-I018 ("namespace checkpoint as an indexed sorted run") already exists in the engine; it is withdrawn as
  a proposal. What remains measurable: the overlay's per-row cost below the floor, and the open-time
  verification of the whole covered journal prefix (SHA-256 per 16 MiB block; the journal directory, generation
  included, holds 427 MB at 10^6 objects), which grows with a journal that is never sealed (F16-004, F16-I012).
  That this hashing dominates the 476 ms open is inferred from the source, not profiled.
- H1/H2, the holdout result and the per-object metadata cost map are unaffected: they count durable bytes.

# F16 decisions, maturity and handoffs

## 1. Answer to the principal question
For collections of small objects, the engine's division into per-version manifest objects, separately framed
pack records and a raw JSON visibility journal costs more than all remaining codec levers: ~850 B of durable
metadata per object (npmA 845, H-npm 852, H-json2 875) where one authenticated row per version needs 65-125 B.
Changing the foundational abstraction (one sorted keyspace whose row is at once journal record, manifest and
locator) removed that cost at identical payload bytes and kept exact reads, crash recovery, damage refusal and
exact reclaim in a working prototype. On the frozen holdout it halved the H-npm store against the production
cold tier at equal GET p50; at 10^6 synthetic objects it stored 719.9 MB against 1,672 MB at byte-identical payload. For large, versioned and incompressible objects the abstraction changes nothing
(+-3%), and the engine's delta lanes, mature S3 surface and online maintenance remain decisive. The upside is
real and concentrated; the production gap is large (section 5), so the recommendation is a staged program that
starts inside the current engine.

## 2. Cost map (measured; per small object unless stated)
| cost | engine v1 | engine binary lane | OT-1 (OT-1b) | semantic or representation |
|---|---:|---:|---:|---|
| durable namespace + version metadata (npmA / H-npm) | 845 / 852 B | 686 / 695 B | 112 / 104 B (65 B) | identity, size, ETag, type, metadata and location are semantic (~65-125 B); the manifest object, its pack record, the second record header and index entry, UUIDs and JSON are representation |
| of which manifests / record framing / journal | 295 / 181 / 369 B | 220 / 181 / 285 B | rows + block index + bloom | the object SHA-256 is written ~7 times per version |
| history per mutation (kept forever) | 369-401 B raw JSON, never compacted | 285-309 B | 61-70 B (DEFLATE-9 body-free archive, `KeepLog`) | keeping history is an owner decision; its encoding is representation |
| payload at the same codec | identical bytes (H-npm DEFLATE 14,413,890 vs 14,423,505) | | | no difference: CDC, dedup and codec are shared |
| production cold move (H-npm) | chunk packs 15.01 MB, manifests 5.18 MB, journal 5.83 MB | | payload 11.26 MB, rows+index 1.0-1.6 MB | ~10 MB of the 13.8 MB gap is metadata; ~3.7 MB is chunk coding (framing 1.28 MB est.; cold dictionary sampling, F15-001) |
| store, 200K synthetic ~1 KB objects | 299.3 MB | | 92.2-152.9 MB (OT-1b 83.1-144.0 MB; 95.6 MB with history) | SQLite control 180.4 MB |
| open, 200K objects | 401 ms, 352 B/object heap (whole namespace in the overlay, below its 2^18-row floor) | | 2.2-28 ms; 15 B/object (16 KiB blocks), 166 (per-object index); OT-1b 0.8-2.2 ms, 4.9-5.2 B/object | the engine pages its namespace above the floor (B3); see the 10^6 rows |
| store, 10^6 synthetic ~1 KB objects | 1,672 MB: payload 649.5 MB, journal dir 426.8, manifests 292.4, locator 111.5, record framing 192 | | 719.9 MB (OT-1b DEFLATE): payload 649.5 MB, rows 67.7 MB; 16 KiB blocks 540.1 MB at GET p50 99 us | identical DEFLATE payload bytes; 1,023 vs 70 B/object beyond payload |
| open / heap / GET p50 / LIST, 10^6 | 476 ms / 68 B/object / 25.3 us / 0.31 s | | 6.5 ms / 4.9 B/object / 18.5 us / 1.15 s | the open re-hashes the covered journal prefix (F16-010, inferred); OT-1 LIST is an implementation cost (F16-I017) |
| PUT, 10^6 (one writer, fsync per PUT) | 403 s, 10.5 GB device writes; maintenance 72 s | | 228 s, 5.95 GB; compaction 42 s | |
| PUT device writes, 1 KB objects, 1 / 16 writers | 10.2 / 3.7 KB | | 5.2 / 2.6 KB | page-granular fsync of segment + manifest + journal vs one WAL append |
| churn 20K (overwrite 1/2, delete 1/4), after prune | 35.4 MB (journal 18.3 MB) | | 8.9 MB without history; 10.8 MB with history (OT-1b LZRC + dictionary 8.8 MB) | |
| LIST 200K | 106 ms (overlay) | | 212-565 ms | OT-1 implementation (row decode per block, F16-I017) |

Inputs: raw/cost-dev.jsonl, raw/ot-small.jsonl, raw/holdout/, raw/cost-scale.jsonl, raw/ot-scale.jsonl,
raw/churn.jsonl, raw/churn-engine-breakdown.txt, raw/post/, raw/hver/, raw/scale1m/.

## 3. Candidates ranked
| rank | candidate | measured value | applicability | engineering risk | transition |
|---|---|---|---|---|---|
| 1 | Unified object table OT-1 / OT-1b (F16-I001/I002) | holdout H-npm -50.6% vs cold v1, -45.7% vs cold binary lane, GET p50 0.93x (history charged: -47.0%); hot DEFLATE -41.6% at identical payload; heap 5-46 B/object (OT-1b) | stores dominated by small objects (package trees, JSON/config collections, logs); neutral on large objects | high: new format, write path, compaction, missing S3 contracts | staged (section 6); a new store format behind a fence |
| 2 | Compatible engine step: journal-carried locator for single-chunk objects + sealed compressed journal + cold manifest coding (F16-I011, F16-I012, F15-I011/I012) | modeled, not built: ~850 -> ~160-260 B/object | same | medium: journal record format, gc reachability, recovery readers | inside the engine with a format fence |
| 3 | Remote-first store on OT-1's immutable files (F16-I008) | screened | remote tiers; few large immutable files and one small manifest per generation | medium-high | after rank 1 stage 2 |
| - | Key-ordered value blocks (F16-I003) | 11-17% more bytes saved, GET 4.4-35x | archive tiers only | low | option inside rank 1 |
| - | Conventional B-tree table, SQLite (F16-I020) | npmA 344, jsonA 970, H-npm 318 B/object overhead; put writes 1.3x the engine's | none | - | rejected control |
| - | Prolly tree (I007), cohort layout (I009), Bitcask (I010) | screened | sync/diff; interleaved writers; none | - | deferred / unexplored / rejected |

## 4. Decision table
| mechanism | benefit (measured) | complete costs | conditions | evidence level | alternatives | disposition |
|---|---|---|---|---|---|---|
| M1 one row per version (no manifest object, no separate journal record, no per-record framing) | 845 -> 104-124 B/object; H-npm -41.6% hot, -50.6% cold | new row format; history must be kept separately (61-70 B/mutation); chunk lists inline in rows (F16-I016) | small objects; history archive charged | dev + frozen holdout + 200K synthetic | rank 2 compatible step | DEEPEN (staged) |
| M3 run-scope dictionary with per-object coding | npmA -24% value bytes vs no dictionary; GET unchanged | LZRC at flush is 3-10x slower (F16-I004) | text-like small bodies | dev + holdout | larger dictionaries (F16-I013) | DEEPEN with tiered recoding |
| OT-1b direct records | -1.4 to -4.6% bytes (dev, holdout families), -5.8 / -9.8% (200K); heap 145-170 -> 5-46 B/object; GET unchanged | none measured | per-object coding | post-holdout runs on dev, holdout and 200K (not holdout-confirmed) | per-object index entries | DEEPEN (confirm on fresh data) |
| M2 key-ordered value blocks | 11-17% more bytes saved | GET p50 4.4-35x | whole-object reads only | holdout C4 FAIL | cache (F16-I015) | REJECT as default; HOLD for archive tier |
| M4 WAL-first with group commit | device writes 0.51x (1 writer), 0.70x (16 writers) | throughput equal at 16 writers (engine already batches) | small PUTs | churn 20K | engine batching | HOLD |
| M5 bounded resident index (block index + bloom) | the engine already has one (B3 paged namespace generations); at 10^6: heap 68 vs 4.9 B/object, open 476 vs 6.5 ms | LIST slower in the prototype | - | 200K (below the engine's overlay floor) and 10^6 synthetic | - | REJECT as a proposal (already in the engine; premise wrong, RECONCILIATION.md); open-time journal hashing is F16-010 / F16-I021 |
| Journal retention as raw JSON forever | - | 52% of a pruned churn store | every store with churn | churn 20K | sealed compressed history (F16-I012) | DEEPEN the encoding (retention itself is an owner decision) |
| SQLite-style B-tree table | - | 318-970 B/object overhead, more device writes | - | control | - | REJECT under measured conditions |

## 5. Maturity matrix (OT-1)
| contract | status |
|---|---|
| exact GET/range with SHA-256 verification; HEAD; LIST and prefix LIST; versions; delete markers | implemented, tested (model test) |
| acknowledged write survives a process cut at 6 publication/compaction boundaries; no mixed state | implemented, tested (72 cuts) |
| damage refusal without older-version fallback | implemented, tested |
| exact reclaim of separated chunks after retention; blob rewrite below 50% live | implemented, tested in model and churn |
| fsync ordering under power loss | implemented, reviewed, NOT tested |
| concurrent PUT vs compaction | implemented (RW lock), not stress-tested; 16-writer churn passes |
| history (audit log) | implemented as body-free DEFLATE archive; no reader or replay tool |
| multipart, conditional writes, auth/ACL/policy, encryption, delimiter LIST, string version IDs, quotas, ENOSPC behaviour, tiers, remote placement | missing |
| incremental compaction, bounded compaction memory, online compaction concurrent with reads | missing (full merge holds the store lock) |
| delta representations, optimizer, plan cache, namespace checkpoints | missing |
| signed HTTP path | missing: all timings are substrate level |
| migration from engine stores | missing (export/import only) |

## 6. Staged program and pilot boundary
- **Stage 0 (engine, compatible; highest-upside compatible step).** Behind a FORMAT feature fence: single-chunk
  objects publish one binary journal record carrying the chunk locator, size, SHA-256, ETag, type and metadata,
  and no manifest object; journal prefixes covered by a namespace checkpoint are sealed into compressed segments
  (history kept, F16-I012); cold moves code remaining manifests with a shared dictionary (F15-I012). Gates: crash
  cuts at publication, gc reachability through journal records, recovery and audit readers of sealed segments,
  differential reads against the current layout, old binaries refuse fenced stores.
- **Stage 1 (namespace generation rows carry the locator).** The engine's B3 namespace generation is already a
  paged, sorted, CRC-verified row table (manifest UUID, SHA-256, size, ETag, type): OT-1's row store minus
  locators and bodies. Let its rows for single-chunk objects carry the chunk locator written by stage 0, so a
  GET resolves from one namespace page; give sealed journal segments stored digests so an open re-hashes only
  the tail (F16-I021). Gates: differential reads at every consolidation, open at 10^6-10^7, LIST latency.
- **Stage 2 (small bodies inline in runs).** Objects below a threshold move from packs into the run's value
  section (OT-1b direct records, run dictionary) during compaction; large objects stay in packs with delta lanes.
- **Stage 3 (optional).** WAL-first write path and remote-first placement (F16-I008, I014).
Rollback: stages 0-2 are new store formats; rollback is export/import, so each stage needs its own fence and an
owner decision. No stage weakens acknowledgement-before-visibility, full-digest identity or journal history.

## 7. Where the current architecture wins and boundaries to keep
- Versioned large objects: the engine's delta lanes beat any CDC layout (F15 def-archive on ts-js; H-ver cold 307,200 B vs
  engine cold CDC 700,416 B and OT-1 663,552 B, raw/hver/); OT-1 has none.
- LIST is faster in the engine (0.31 s vs 1.15 s at 10^6); point GET is not (25.3 vs 18.5 us at 10^6); block-coded
  runs cost GET latency.
- Its B3 paged namespace generation already bounds resident memory (68 B/object at 10^6); F16 first missed it
  (RECONCILIATION.md correction) and builds on it in stage 1 instead of replacing it.
- Production contracts listed as missing in section 5.
- Keep: full SHA-256 content identity (F14 D1), CDC + content-addressed storage for large objects, the separation
  of the large-object content layer from the namespace, acknowledgement only after durable publication, explicit
  retention and history (changing its encoding, not its existence).

## 8. Handoffs
- **F17 (joint optimization).** (1) Once per-object metadata falls to ~100 B, codec context becomes the main
  lever again: optimise run/pack dictionary size and selection (F15-001, F15-I005, F16-I013) jointly with run size.
  (2) The GET bound decides block size: per-object coding plus a dictionary is the operating point; blocks only
  for archive tiers. (3) Schedule LZRC as recoding in compaction, not at flush (F16-I004). (4) Journal retention
  encoding (F16-I012) is an owner decision with a 5x byte effect on churned stores; with per-segment digests
  it also bounds open-time hashing (F16-010, F16-I021). (5) Stage 0 as a candidate
  queue item with the gates above.
- **F18 (unexplored, high upside).** Remote-first OT-1 (F16-I008); prolly-tree namespace for store-to-store sync
  (F16-I007); cohort layout under interleaved writers (F16-I009); exact cross-run reachability summaries for
  leveled compaction (F16-I019, F16-I006); delta frames in the blob layer (F16-I005).

# F16 architectures: OT-1 specification and screened alternatives

## 1. Authority graph today (89cf2f4) and what each node costs
| node | what makes it durable | per small object (npmA, after maintenance) |
|---|---|---|
| namespace (current + history) | append-only visibility journal `journal/visibility.log` (ZSJ1 records, JSON payload: bucket, key, manifest UUID, manifest SHA-256, size, ETag, content type, version ID) | 369 B (v1), 285 B (binary journal) |
| version description | one immutable manifest object (JSON or ZMF2): format versions, UUID, length, chunk refs, object SHA-256, ETag, content type, metadata, created-at, version ID | 295 B stored (v1), 220 B (binary) |
| content | CAS chunk records in segments/packs, 44 B record header + 52 B index entry each | 181 B framing (two records per object: chunk + manifest) |
| locator | DF14/18/21 fingerprint runs (2.5 B/record resident, 58.5 B/row disk) | rebuilt from packs; on disk at 10^6 objects: 111 B/object after maintenance |
| resident state | B3 namespace generations (section 7a of `zeros3.go`): an immutable, paged (16 KiB), prefix-compressed table with a sparse first-key directory, CRC-verified pages in a 32 MiB cache, plus sorted overlays that consolidate at 2^18 rows (2^21 during replay); a published generation is bound to the journal prefix by a chained SHA-256 that every open re-verifies | below 2^18 rows the whole namespace sits in the overlay (~350-410 B/object heap); 68 B/object at 10^6 (corrected after the 10^6 run, see RECONCILIATION.md) |
| caches | plan cache (DF24, disposable), chunk cache, frame cache | not charged here |

Publication: chunk records durable, then manifest, then journal record (fsync); retirement by gc reachability.
Reconstruction: journal replay (or namespace checkpoint) -> manifests -> chunk locators.

## 2. OT-1 (prototype: `code/zeros3_f16_ot_test.go`, build tag `f16ot`)
**Idea.** Every durable fact is a row in one sorted keyspace: `n bucket\0key` rows (one per object version:
seq, flags, mtime, size, SHA-256, MD5, content type, metadata, and either an inline body location or a CDC
chunk list) and `c sha256` rows (location of a separated chunk). The row is at once the journal record, the
manifest and the locator. Small bodies live next to their rows in the same run; large bodies are CDC-chunked
into content-addressed blob files.

**Files.**
- `wal-N.log`: header `F16W`, records `[len u32][crc32c u32][seq u64, new buckets, rows]`; a commit group is one
  write + one fsync. Inline bodies travel in the WAL record.
- `run-N.ot`: header `F16R`; optional dictionary stream (LZRC, 32 KiB, engine trainer); value section (key-ordered
  blocks of inline bodies, each block coded raw/DEFLATE/LZRC, with or without the dictionary; exact duplicate
  bodies stored once per run); meta section (rows, front-coded keys, blocks of ~8 KiB; a key's versions never
  span blocks); index (per block: offset, stored/logical length, codec, SHA-256 of stored bytes, first/last
  key); bloom filter (10 bits/key); footer (`F16F`, offsets, seq range, row count, SHA-256 of index||bloom||footer).
- `blob-N.ob`: header `F16B`; records `[sha256][logical][stored][codec]` + coded chunk.
- `MANIFEST-G` (JSON): store id, generation, next file number, last flushed seq, runs (newest first, each with its
  tail SHA-256), blob files, buckets, live WALs, archived WALs. `CURRENT` = `MANIFEST-G <sha256>`.

**Trust chain.** CURRENT -> manifest SHA-256 -> run tail SHA-256 -> block SHA-256 -> row -> object SHA-256
(inline) or chunk SHA-256 (blob record) -> object SHA-256. Range reads verify every chunk they touch; inline
bodies are checked whole (they are at most 64 KiB).

**Publication and recovery.**
- PUT: (large: blob records written and fsynced) -> WAL record (chunk rows first, then the version row) written
  and fsynced -> visible. A new WAL or blob file is named by a published manifest before it holds anything
  acknowledged.
- Flush: memtable -> new run (fsync file, fsync dir) -> manifest naming it with `LastSeq`, WAL list cleared ->
  dir fsync -> CURRENT rename -> dir fsync -> old WALs deleted (or archived as a body-free history).
- Compaction: full merge of all runs; retention (all versions, or newest K); live chunk set recomputed from
  kept rows; blob files below 50% live rewritten (each copied record decoded and SHA-checked first); one new
  run + new blob published by one manifest; old files deleted only after the publish.
- Open: CURRENT/manifest checked; every named run's tail checked; WALs replayed (rows with seq <= LastSeq
  skipped); a torn tail of the newest WAL is cut; damage followed by a valid record refuses the open; files the
  manifest does not name and that the engine owns (`run-`, `blob-`, `wal-`, `MANIFEST-`, `CURRENT.tmp`) are
  deleted; a directory with store files but no CURRENT refuses (never re-initialised).
- Reads never fall back past a damaged block: a meta block that fails its digest fails the lookup instead of
  exposing an older version from an older run.

**Guarantees.**
| guarantee | status |
|---|---|
| acknowledged PUT/DELETE survives a process cut at any of 6 boundaries (WAL written/synced, run written, manifest written/published, compaction written) | implemented, tested (TestF16OTCrash, 72 cases) |
| reopen yields the state before or after an unacknowledged operation, never a mixture | implemented, tested |
| random workload with flush/compact/reopen/cut matches a reference model (content, versions, list, prefix list, ranges) | implemented, tested (TestF16OTModel, 6 seeds x 900 ops, DEFLATE/LZRC, dictionary, history archive) |
| damage refused or reported: value block, meta block (no older-version fallback), run tail, missing run, blob record, manifest, missing CURRENT, torn and mid-log WAL damage | implemented, tested (TestF16OTDamage) |
| fsync ordering (file, then directory, then CURRENT) | implemented; reviewed, NOT tested under power loss (tests cut the process; data written before the cut is visible) |
| concurrent PUT vs compaction cannot drop a chunk a PUT is about to reference | implemented (store-wide RW lock: PUT shared, compaction exclusive); not stress-tested |
| exact reachability for reclaim | implemented (full merge recomputes the live chunk set) |
| S3 surface: multipart, conditional writes, ACL/policy, encryption, delimiter listing, version IDs as strings, tiers, remote, namespace checkpoints, quotas, ENOSPC behaviour | **missing** |
| incremental compaction (levels), bounded compaction memory, online compaction concurrent with reads | **missing** (full merge holds the store lock and loads all rows) |
| delta representations, optimizer, plan cache | **missing**; blob layer is where they would go |

## 3. Screened alternatives (not built; see IDEAS.md)
| id | architecture | verdict | reason |
|---|---|---|---|
| A2 | prolly/Merkle namespace tree (content-defined B-tree over rows) | DEFERRED | gives cheap snapshots and sync diffs; costs a rewrite of the path per mutation (log2 n nodes) and the same row bytes; OT-1's runs already give immutable snapshots per manifest generation |
| A3 | remote-first store (runs and blobs as immutable remote objects, local cache) | PROMISING | OT-1's files are immutable and named only by a small manifest, which is exactly the shape object stores reward; engine's remote tier (DF22/23) moves packs but keeps journal/manifests local |
| A4 | cohort/generation layout (ingest-order blocks) | UNEXPLORED | not separable here: the panels are ingested in key order, so ingest-order and key-order blocks coincide; key order also serves LIST and prefix scans |
| A5 | log-only store (no runs; WAL segments indexed in memory, Bitcask) | REJECTED | resident index is per key (as the engine's), compaction rewrites bodies, and no grouped coding |

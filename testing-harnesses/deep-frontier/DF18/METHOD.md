# DF18 method

## What was measured

**Native locator (canonical).** `zeros3_df18_linux_test.go` writes sealed
native pack-v1 files of 16,384 records, with 1% duplicate copies of earlier
records, at 1, 4, 16 and 32 Mi unique records (`workload.json`). Record *i*
has the 8-byte payload LE(*i*) and digest SHA-256(payload). Any location
can therefore be read back through `packState.readPacked`, which verifies the
digest. Each population runs in its own process, so the VmHWM/RSS values describe
only that population. The panel measures:

- cold (page cache advised away) and warm open of the canonical store;
- resident locator arrays, Go heap and RSS deltas per record;
- 200k single positive, absent and near-miss lookups (a member with its last
  byte flipped, which defeats prefix routing and filters);
- batched lookups with one and four workers;
- ingest of min(N/4, 4 Mi) new records through the native
  `publishPack` path. Each batch is first probed with `bestMany`, with half of
  the probed chunks being existing records under Zipf(1.1) popularity. Two
  concurrent readers assert that every acknowledged record stays
  discoverable;
- retirement of 30% of the original packs, followed by the native purge merge;
- a cold reopen;
- a payload-verified exact read of a 20k–40k record sample after every stage.

Copy amplification counts every record copied by background merges
(`locMergeStats.RecordsIn`) and publish-time merges. The latter are counted
by `locSyncRecordsIn`, the only production change in DF18: one
process-wide counter. Peak heap is sampled every 20 ms with
`runtime/metrics`.

**Ordinal generation (DF14 opt-in).** Each population also builds the
DF14 ordinal sidecar with its native builder. The panel records construction
writes and then measures cold and warm lookups.

**Fingerprint runs (research prototype, not engine code).**
`zeros3_df18_runs_linux_test.go` stores immutable run files.
Each file holds locator rows in `cmpLocRec` order (52-byte `locRec` plus
CRC32C). These are followed by one 32-bit fingerprint per row, a bucket-end
table, a pack-name table, and checksums for every resident section.
The fingerprint holds the 32 digest bits after the bucket bits. Resident
memory is fingerprints, buckets and the pack table (5.0 B/record). A
fingerprint match reads one 56-byte row with `pread`. The CRC and all 32
digest bytes are checked before a location is returned. A fingerprint
therefore never decides an answer. A digest whose fingerprint is absent is
certainly absent, because a present digest always matches its own row.
Construction writes one run per pack from the validated native pack index,
then merges 64 runs at a time. Its memory is bounded by one pack plus the
output fingerprints. During ingest, every new pack becomes a run, and eight
runs of a size tier are merged (size-tiered compaction). A rename publishes
the manifest. Packs not covered by a published run are indexed in memory
from their own pack indexes, exactly as the engine does today. As a result,
a missing, stale or damaged run costs only that fallback.

**Bounded memory.** Using cgroup v1 memory, the 33.5M+4.2M record store was
opened with a 1,024 MiB limit and a 384 MiB limit. Each limit covers both
RSS and page cache.

**Dedup admission (authentic).** `fetch.py` pins 94 objects in
`fixtures.tsv`: 64 caniuse-db `data.json` versions, the last patch of 23
TypeScript minors, and 11 held-out GNU grep release tars, all
SHA-256-verified. The panel chunks each history with the native CDC chunker
and with a research 8 KiB-target FastCDC-style cut using the native gear
table (measured mean 18 KiB). Uploads are replayed forward, reversed, and
interleaved across families. Each duplicate byte is attributed to the
narrowest scope that would have found it: the same object, the previous
version of the key, the last W uploads, or only the global index.

## Validity limits

- The native scale fixtures use tiny payloads. They measure metadata
  costs, not payload I/O. Authentic payloads were not used at tens of
  millions of chunks. The 32M population needed 3.4 GB of packs.
- The 16M canonical/ordinal process overlapped compilation and a 3-second
  development run. The 32M canonical process overlapped one 3-second run.
  The run-prototype scale processes ran alone.
- "Warm" panels for ordinals and runs follow a cold panel. At 16M and above,
  their row and sidecar pages are mostly uncached, so these are first-touch
  costs. The `repeat` rows in `bounded-*.log` re-run the same queries and
  show the cached cost.
- The run prototype keeps old run files open for the panel's lifetime. An
  engine version would release them by snapshot epoch, as the locator frees
  levels today.
- The run prototype uses `pread` (portable, no mmap). Cached positive
  lookups cost about 1.5 µs, against 0.9 µs for resident canonical lookups.
- The authentic histories are same-key version series. They do not
  exercise cross-key duplication such as vendored files shared across
  unrelated objects.

## References

- Borg data structures: a resident chunks HashIndex with an 80-byte
  on-disk entry and ~100 B/entry in memory (88–120), ~2× transient on
  resize, persisted as immutable index fragments and rebuilt from packs.
  <https://borgbackup.readthedocs.io/en/latest/internals/data-structures.html>
- Xet: ~64 KiB chunks, xorbs of ≤8192 chunks (~64 MiB), shards
  registering xorb chunk lists, and global dedup queried only for chunks
  with hash % 1024 == 0 after local/session dedup.
  <https://huggingface.co/docs/xet/index>,
  <https://huggingface.co/docs/xet/upload-protocol>
- Xia et al., FastCDC (USENIX ATC 2016): gear hashing with normalized
  chunking, the cut family the native CDC follows.
  <https://www.usenix.org/conference/atc16/technical-sessions/presentation/xia>
- O'Neil et al., The Log-Structured Merge-Tree (1996), for the level and
  tiering write-amplification trade-off;
  Aggarwal and Vitter (1988) for bounded-fan-in external merging, also
  cited by DF14.

# DF21 method

## A0b: baseline repairs

Each recurring failure was reproduced on the unmodified branch head
(8b56c5a) and its cause read from the code before any change. Dispositions
and receipts: `raw/a0b-dispositions.txt`, `raw/a0b-rx14.txt`,
`raw/a0b-df10-df11.txt`. No assertion was weakened: RX14 keeps its outcome
rules and only writes the watermark pair a real writer leaves; B9 keeps its
selection assertion and pins the toolchain that links its fixture.

## A0: integrated locator (engine, `zeros3.go` section 4c)

**Design.** DF18's fingerprint-run prototype was ported into the native
locator, not beside it. A run is one more kind of immutable level in
`packState.levels`, alongside the resident levels and a DF14 generation
level; runs are always a prefix. Changes from the prototype:

- 16-bit fingerprints after the bucket bits (8 rows per bucket): 2.5 B per
  row resident instead of 5.0. A false fingerprint match costs one checked
  row read (rate ≈ 8/65,536 per absent probe per run).
- A pack table holding each covered pack's descriptor, index CRC and row
  count, so an open binds runs with one header/footer read per pack and
  no pack-index scan. A pack is covered only if its identity matches and
  the runs account for every indexed record; otherwise it is dropped from
  every run's binding and indexed from its own pack index.
- Rows are checked for CRC, bucket and fingerprint position, pack and
  tier, and payload bounds. Any failure rebuilds that run's packs into a
  resident fallback level (answers stay exact), and the background then
  rewrites the run from that level.
- Crowded fingerprint spans (digests made to collide) are binary-searched
  with row reads: 9.9 reads per lookup at 512 colliding digests, against
  all 512 in the prototype.
- A bounded set-associative row cache (4 MiB, allocated with the first run).
- Background work in the existing merger goroutine: spill the oldest
  resident level when resident records exceed 1 Mi (open-segment records
  stay resident), size-tiered merges of 8 runs of one class, a rewrite of a
  run once a quarter of its rows belong to retired or dropped packs, and
  repair. Merges stream rows (memory: the output's fingerprints). The
  manifest (`locator/runs.json`) changes before the snapshot swap; a swap
  that lost a race with a reload is discarded and the reload's binding
  wins. A superseded run file is unlinked; snapshots keep its descriptor.
- An open of a store whose uncovered packs exceed 1 Mi records builds runs
  in 1 Mi-record batches (bounded memory) instead of loading every record.
- Every reload (open, maintenance, tier moves) binds the manifest, so a
  maintenance pass no longer rebuilds the whole locator from pack indexes.

**Correctness tests** (`zeros3_df21_locator_linux_test.go`): exact
differential against the all-resident locator on every member, absent and
near-miss digest (copy sets, primary tier, `bestMany`, `primaries`,
`distinct`, verified reads); reopen; damaged rows; truncated run; lost
manifest; retire and purge; stale and missing packs; crash before rename;
hostile prefixes; an online lifecycle (PUT, overwrite, cross-key sharing,
concurrent GETs, prune, repack, reopen); authentic dedup differential over
the 40-object DF20 corpus. The whole root suite was also run with runs
forced on (`ZEROS3_LOCATOR_RESIDENT=64`).

**Scale panel** (`TestDF21Scale`, `scale.sh`): DF18's fixtures (identical
inventories), DF18's open/lookup/ingest/retire helpers, one process per
lane, nothing else running. `merged` waits for the background to settle
before measuring. Bounded lanes run in cgroup-v1 memory limits that cover
RSS and page cache.

## Layout and compaction

**Lifecycle lanes.** `TestDF20Lifecycle` (DF20's harness: staggered
releases, background policy per epoch, prune to 2 versions, maintenance,
deep verify, exact read-back) with DF21 additions: allocation by file class
(`st_size` against `st_blocks`), pack size distribution, framing and
dead bytes from a reachability scan (`df21Topology`); per-phase object-store
operations (every new or resized file is a PUT, 8 MiB multipart above 8 MiB;
every removed file a DELETE); and a traced read panel. Lanes run with
GOMAXPROCS 2 on a fixed CPU pair; two lanes ran concurrently on disjoint
pairs (disclosed; held-out arms ran as baseline/candidate pairs).

**Read traces.** `TestDF21ReadPanel` runs in a child process under
`strace --seccomp-bpf` and reads every retained version whole and at 12
random ranges (4 KiB, 64 KiB, 1 MiB) through the ordinary object reader. A
marker `stat` starts each request, so every `pread64`/`read` on a store
file is attributed to its logical request, whatever cache or reader path
served it.

**Remote model** (`remote_model.py`, a model, not a measurement): each file
is one object and each physical read one ranged GET (S3 serves one range
per GET), optionally coalesced with the gap transferred. Latency per
request: waves of up to 8 parallel GETs, each wave paying first-byte
latency plus its largest transfer at 85 MB/s per connection; first-byte
30 ms and 100 ms (S3 performance guidance cites 100–200 ms first-byte
latency for large requests; small in-region GETs are typically tens of ms).
HDD: 8 ms per discontiguous read, 150 MB/s; SSD: 80 µs, 2 GB/s. Prices:
S3 Standard $0.0004 per 1,000 GETs and $0.005 per 1,000 PUTs; infrequent-
access classes bill an object below 128 KiB as 128 KiB.

**Candidates.** Benefit-screened placement (DF20's MinBenefit 0.25) as the
default; small-pack consolidation (live packs under 1 MiB merged once 4
accumulate in a tier: tiered, so a byte is rewritten about
log₄(1 MiB / pack size) times); bounded-delay settle (harness policy: a
family is optimized once its oldest unoptimized release is D epochs old).
Screens on the dev set, then one frozen held-out run (`FROZEN.md`,
`verdict.py`).

## References

- restic design: packs are blobs followed by a header and a 4-byte header
  length, so only the tail is read to enumerate a pack; index files map
  blobs to packs and are superseded on repack.
  <https://github.com/restic/restic/blob/master/doc/design.rst>
- Borg 2 internals: immutable chunk-index fragments rebuilt from packs on
  damage; `compact` rewrites a pack only above a `--threshold` of unused
  bytes and merges very small packs; ~100 B per chunk resident.
  <https://borgbackup.readthedocs.io/en/latest/internals/data-structures.html>
- Xet upload protocol: ~64 KiB chunks, xorbs ≤ 8,192 chunks / ~64 MiB,
  shards register xorb chunk lists, global dedup queried for 1 in 1,024
  chunks. <https://huggingface.co/docs/xet/upload-protocol>
- Rosenblum and Ousterhout, *The Design and Implementation of a
  Log-Structured File System* (SOSP 1991): cost-benefit cleaning.
- O'Neil et al., *The Log-Structured Merge-Tree* (1996); Dong et al.,
  *Optimizing Space Amplification in RocksDB* (CIDR 2017): tiered vs
  leveled write and space amplification.
- Fan et al., *Cuckoo Filter* (CoNEXT 2014) for fingerprint sizing; the
  run fingerprints are a sorted-bucket variant without relocation.

# DF130: large-object ingestion, packed import and upload
Baseline research/next 16e2c009 (DF126/DF127, engine ca0edac9). Contributor slot 3; DF131 integrates, qualifies and
publishes. Frozen engine blob bb659a72. New stores gain one format feature (`packroot1`); wire, chunking and encodings are unchanged.

## Cost map (raw/profile-base.txt; HTTP cells from code/wbench)
A PUT of 1 MiB or more costs about 6 CPU-ms per MB: SHA-256 42-44%, MD5 (the ETag) 24%, system calls 9-12%, copies 6-10% (the bench's own included), chunking 6%.
Each byte passed SHA-256 four times: object, chunk, pack body (the pack's name), and the staged pack read back after its fsync.
The first two are contract. An import into a new store, and every chunk sent by `sync` or `replicate`, became a file, an fsync
and a rename of its own, which maintenance later read back and wrote again into packs.

## Changes (zeros3.go)
1. **Staged packs are proven by a tag.** The read-back after the fsync compares a 128-bit GMAC per record (random key per process)
   with one taken from the bytes handed to the writer. It replaces the second SHA-256 for uploads and imports. Maintenance keeps SHA-256.
2. **Rooted packs.** A pack of raw records, or a segment sealed into one, is named by the SHA-256 of a version 3 header plus its index
   (footer version 3, record layout unchanged). The index names every payload by SHA-256, so the id still fixes every byte; the
   id is now checked at every load of the index. Parity, remote read index, scrub and deep verify prove such packs record by record.
3. **The ingest pipeline starts at 1 MiB** (was 2), where the segment route ends.
4. **A large upload ends in a small pack.** Up to 8 MiB after the last full pack used to become loose files.
5. **An import that creates its store** starts it at the segment level, so chunks and manifests go into packs and segments.
6. **Chunks uploaded by native clients** take the PUT route (segment batch, pack, else loose). A full 8 MiB still stays published if
   the transfer breaks off, so a retry resumes as before.

## Results (4 vCPU, ext4, loopback; corpora.tsv fixed before the held-out fetch; aa = baseline against itself)
Held-out content, median of 3 interleaved rounds, a sample of objects read back (raw/put-holdout.jsonl):

| PUT size : clients | MB/s base / aa / new | p50 ms base / new | CPU ms per MB base / new |
|---|---|---|---|
| 1 MiB : 1 | 125 / 120 / **157** | 8.1 / 6.5 | 8.0 / 6.9 |
| 1 MiB : 4 | 350 / 373 / **425** | 11.2 / 9.5 | 6.8 / 5.5 |
| 1 MiB : 16 | 414 / 410 / **448** | 37.5 / 32.8 | 6.6 / 5.6 |
| 4 MiB : 4 | 435 / 441 / **478** | 37.7 / 33.7 | 6.5 / 5.5 |
| 16 MiB : 2 | 431 / 425 / **473** | 78 / 72 | 6.2 / 5.2 |
| 71 MiB : 1 (306 files, now 9) | 410 / 425 / **492** | 179 / 148 | 6.2 / 5.0 |
| 64 MiB in 8 MiB parts : 2 | 322 / 311 / 338 | 425 / 384 | 8.3 / 7.5 |
| 4 KiB : 8 and 256 KiB : 4 (controls) | 22.5 / 22 / 22.2 and 232 / 237 / 245 | level | level; 9.3 / 8.5 |

An existing store (no `packroot1`) gains 4-11% throughput and 5-9% CPU. Peak RSS: at most 10 MB more. A 4 KiB PUT
stream beside the load: p50 4.4 ms against 3.5 / 3.6 at 1 MiB : 4, lower than the baseline at 1 MiB : 16 and 71 MiB, else within the A/A spread.

| held-out, 679 MB in 15999 objects | baseline | new |
|---|---|---|
| import into a store it creates (226 MB bundle): time / CPU s | 6.4-7.2 / 8.9-9.7 | 1.1-1.3 / 2.7-3.3 |
| written by the import / allocated / files | 801 MB / 781 MB / 34896 | 226 / 225 / 19 |
| import and restore until usable, s | 9.1-10.0 | 3.9-4.5 |
| 140 s of maintenance later: allocated / peak / server CPU / server writes | 397 / 992 MB / 18.7 s / 282 MB | 232 / 232 / 4.4 / 9 |
| the same with loose files aged two days (best case for the baseline) | 356 / 1006 MB | 231 / 232 |
| peak RSS of the import | 66 MB | 82 MB |
| `sync` of the tree: time / CPU s (4 baseline runs, 2 new) | 8.6-10.1 / 12.3-13.7 | 6.1-6.4 / 7.8-8.0 |
| `sync`: written / allocated / files | 764-771 / 717 MB / 18899 | 632 / 604 / 88 |

Every object of every import read back exactly and deep verify passed. Import into an *existing* store that already packs is level
to about 8% faster (raw/import-packed-store.txt); into an existing empty store it is unchanged, by the DF90 contract.

## Contract notes
- **DF90 kept:** an import never raises an existing store, empty or not. Only the store it creates starts higher, and that shuts out no
  build: a new store already names `packhdr2` and `seghdr2`, and every build that knows them supports the level.
- **Compatibility:** builds before DF130 refuse a *new* store by naming `packroot1` (tested with DF127). `ZEROS3_PACK_FORMAT=2` at
  creation keeps one they open; `repack -apply -pack-format 3` moves an existing store. Nothing else raises the feature.
- **What the tag does not cover:** RAM corruption between taking a chunk's digest and its tag, a moment later in the same buffer. The old
  read-back caught that; the segment route (below 1 MiB) never did. Reads verify SHA-256 as before. A digest reused from an earlier read is
  now checked again before its bytes are staged. A CPU without AES instructions would make the tag slow (not measured).

## Tried and not kept
- 1-4 MiB objects through segments: throughput level, 4 MiB with one client 35% slower, a small PUT beside it up to 2x slower (raw/put-dev.jsonl).
- Compressing at ingest (4 MiB text): 145 against 488 MB/s and 4.3x the CPU, for 0.29x the bytes. A policy choice for DF129.
- Comparing with retained buffers instead of a tag would save a little more CPU for up to a pack of memory per upload; not built.

## Tests (raw/suites.txt). No fast, authority or other blanket gate was run
- zeros3_df130_test.go (8 tests). Focused suites, 1057 tests: normal 1006 pass, 1 fail (the identity test read zeros3.go while I edited it;
  it passes on the final tree); retire-all 1000 pass, 7 fail (that one, and six TestAuthority* that fail there on the baseline too).
  They ran before the last engine edit (`putChunk`); after it, 117 focused tests pass normally and 90 under -race.
- Changed fixtures, no assertion weakened: imports that need files use an existing empty store; three tests depended on pack names. One of
  them (TestB5CrashCutsRecover) fails on the baseline too with fixture seed 27: a relayout after a crash can need one more pass.

## Handoff to DF131
- Interfaces: `packIndexIdentity.rooted`, `packRootOf`, `newPackBodyProof`, `verifyPackStaged(..., tags)`, `newPackBuilderAs`, `newArrivalSink`. A
  reader needs nothing new. Whoever hashes a pack body against its id must use `newPackBodyProof`.
- Regenerate the source map and producer sums on the combined tree. Raw packs have new names in new stores: tests that pick "the first pack" may move.

## Limits
One host and file system, 3 rounds; differences under about 5% are not claims. No comparison with other servers was repeated: MD5 and two
SHA-256 passes remain and are contract. Uploads of unknown length still arrive as loose chunks.
Commands: `fetch130.py corpora.tsv SET OUT`; `wbench -arms base=BIN,new=BIN -cells 1M:4 -kind OUT -side`; `impbench.py`, `syncbench.py`, `impused.sh`.

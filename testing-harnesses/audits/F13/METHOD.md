# F13 method

## Question and scope

Principal question: which storage research directions remain promising, and
where ZeroS3 stands against alternatives under equivalent contracts. Three
parts: A, a contract-level comparison from pinned sources plus an audit of the
comparative claims the project has published; B, the highest-value
opportunities with at least one engine-level pilot; C, a ranked roadmap with
falsifiers and negatives. Source pin e8e86c5 (DF27 close, zeros3.go identical
to DF27's qualified fcc250c); rechecked against research/next 57b83ea.

## Evidence classes

- ENGINE: the pinned engine's own functions run in a package test
  (newLZRCEncoder().encodeBlock, setDict, trainPackDict, decodeNativeDict,
  lzrcWorthTrying, findCDCBoundary) plus a generated, diff-checked copy of
  lzrcDecode with a per-symbol hook and an early stop.
- MODEL: arithmetic on ENGINE traces (page rounding, request counts, prices).
- SOURCE: code reading at a pinned version, cited path:line.
- RECEIPT: the project's own raw rows (C19 results) re-analysed.
- CONJECTURE: untested, labelled as such.

## P1 prefix-fetch pilot

For each input, layout (one record per file, or one record per engine CDC
chunk with the codec-6 rule that a record saving less than 1/16 is stored
raw), block size (16 KiB to 1 MiB) and dictionary mode (none, or a pack
dictionary trained by trainPackDict from the file's own records and stored
LZRC-coded), every block is encoded by the engine encoder. The traced decode
records need[k]: the bytes the range decoder has consumed when plaintext
reaches k KiB. Every block's full decode must equal its input; four prefix
decodes per block from the stream truncated to need[k] must equal the input
prefix (84,883 checks, all passed). Stored bytes include each codec-6 table
(36 B header + 36 B per block) and the dictionary's stored stream.

Read model (code/p1_frontier.py): aligned 4 KiB and 64 KiB reads over each
whole file. Whole-block policy = the engine's decodeSpan (all covered blocks,
fetched and decoded in full). Prefix policy = for each covered block, fetch
need[ceil(hi/g)] bytes and decode up to that checkpoint, g = 16 or 4 KiB.
Raw records use the DF23 16 KiB raw grid in every policy. Page bytes:
expected P*((L-1)/P+1) per record range with P = 16 KiB (remotePageBytes)
at a uniformly random grid phase; each record touched is its own range,
which slightly overstates pages for reads that cross records.

Inputs (raw/INPUTS.sha256): caniuse-db 1.0.30001829 data.json and a SQLite
database built from it, typescript 5.9.3 lib/typescript.js (npm tarballs,
sha512 integrity checked), the go1.27.0 vet binary, libpython3.13.so,
zeros3.go at e8e86c5, and two seeded synthetic controls (structured access
log, random bytes). 69,145,739 logical bytes; the CDC layout gives 717
records, mean 94 KiB.

## P2 economics

code/p2_economics.py reprices P1's CDC traces per cold 4 KiB read at 4, 16
and 64 KiB pages, with one GET per read as the lower bound and one per record
touched as the upper bound (1.042 records per read). Prices are the list
prices fetched on 2026-12-03 (raw/p2/PRICES.md); AWS and Cloudflare pages
were unreachable, so they are absent. In-region zero transfer charge is an
assumption, labelled as such.

## Claim audit

Read C19's README, decision document, adapters and raw rows at e8e86c5 (the
last integrated comparison; DF28 makes none). Re-derived each backup
system's empty-repository allocation from C19's init rows, measured an empty
ZeroS3 store with C1/C19's allocation function, and read the pinned MinIO,
restic, Borg and Kopia sources for defaults that change the contract.

## Limits and exclusions

- P1 is not the engine's remote read path: no S3 endpoint, no page cache,
  no read index v2. Authentication of partial blocks is designed and costed,
  not implemented. need[] is at 1 KiB resolution.
- Timings: four jobs ran concurrently on four shared vCPUs; decode
  (~67 MB/s per core) and encode (~3.4 MB/s) throughputs are indicative only.
- One file per pack and a self-trained dictionary approximate the engine's
  pack dictionary (up to 64 records of the pack); mixed packs were not run.
- No competitor was re-run: the MinIO compression-on lane and an
  equal-chunk backup lane are recommended, not measured.
- Not examined: Git LFS cleaning, SeaweedFS, Garage, RustFS internals,
  succinct locator structures beyond DF21's own numbers.
- Full engine suite NOT RUN (no engine change was made).

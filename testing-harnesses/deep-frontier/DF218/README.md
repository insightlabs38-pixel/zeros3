# DF218: training corpora with exact membership, deterministic orders and lineage

Contributor slot 3 of DF216-DF219 (DF219 integrates, qualifies, publishes). Pin research/next 3d9d7c5f (DF212-DF215 integrated). Host: 4 vCPU, 15 GiB, Go 1.27.5, loopback, one store. MB = 10^6 bytes.
Real data: CLEVR as WebDataset (5 shards, 489 MB, 50 000 samples, CC BY 4.0) and C4 validation (99 MB, 45 576 JSON lines, ODC-BY). Consumers: boto3, tarfile, webdataset 1.0.2, each epoch in a process of its own.

## What was missing (cost map on the pin)
- Stores, snapshots and captures keep **files** exactly. Nothing said which **samples** a dataset version has, where each one lies, which order a job saw, or how a version was derived: listing a prefix and reading
  shards gives an order that changes with keys, and webdataset's seeded shard shuffle plus a buffer gives the same order only with the same shard list and is no proof of membership.
- A per-version full export copies data; a native file view of a tree serves files, not samples, and cannot resume a job at sample 40 001 of rank 3.

## What was built (zeros3.go 16zj5; OPERATIONS "Training corpora", PROTOCOL "Training corpora")
1. **`zeros3 corpus build TREE SOURCE...`**: a corpus is a file tree; a generation holds `corpus.json`, content-defined `pages/*.jsonl` and `data/...` by reference (compose, no copy). Sources: snapshots, captures,
   trees, other corpora (by split). Samples from WebDataset tars, JSONL/text lines, or files grouped by key. **Sample ID** = SHA-256 of parts' names and bytes; **root** = SHA-256 over split and pages: exact membership and order.
   Lineage (sources with roots, parents, declared derivation) beside the root. Incremental builds read only pages that a change falls in; the root equals a fresh build's (tested on 60 histories).
2. **Plans**: canonical, global shuffle, or windowed shuffle, by seed and epoch; rank r of w takes every w-th place, so ranks are disjoint and complete; `from` resumes. Served as a WebDataset tar (`wds.WebDataset([presigned URL])`),
   as an index of byte ranges in the tree's S3 names, or one sample with its proof. `verify` from the tree alone; **code/verify.py proves root, pages, items and samples, and recomputes plans, without zeros3.**
3. No store feature, root kind or journal record is new. Generations are tree generations: retention, bundles, captures and archives carry them.

## Measured (raw/clevr.jsonl, last round; raw/clevr-before-spans.jsonl, before reads by page span; raw/controls.jsonl)
| one epoch of CLEVR train, 40 000 samples, 283 MB, 3 rounds | objects + tarfile | webdataset over the tree | corpus, canonical | window | global |
|---|---|---|---|---|---|
| total s | 5.5-6.5 | 6.0-7.3 | 6.4-6.5 | 6.1-6.9 | 5.9-6.5 |
| first sample s | 0.12-0.17 | 0.10-0.14 | 0.16-0.17 | 0.24-0.27 | 0.45-0.63 |
| server CPU s | 0.6 | 0.7 | 2.0-2.1 | 1.9-2.1 | 9.4-10.0 |
| same order when repeated | by seed only | by seed only | **yes, by root** | **yes** | **yes** |
- All arms are bound by the Python consumer (~7 000 samples/s); the corpus costs server CPU (it checks every sample's ID), and a global order 5x that of canonical. Before page spans, global took 8.5 s and 22 CPU s.
- **Index** 8.4 MB for 489 MB of shards (1.7 %), 6.3 MB for C4 (6 %). Build of 50 000 samples 3.6 s, 7.7 CPU s, 8.7 MB written. C4 epochs 2.2-3.0 s. 4 ranks at once (9.7 s): 40 000 distinct samples, 10 000 each. One sample by ranged GETs of its parts: p50 6.6 ms
  (whole shard: 121 ms). By position in a global plan through the command: 650-760 ms, since the plan is recomputed.
- **Next version** (100 samples dropped from one shard, another reordered, the validation shard moved into train): 2.8 s, 2 items indexed, 18 of 27 pages written, 4.1 MB; `diff` says 0 added, 99 removed. A fresh build gives
  the same root. **Elsewhere**: bundle into a new store, verified there (1.9 s), exported files verified by verify.py (2.0 s), a plan's order equal from both.
- **Hard controls**: 3 000 two-part samples of 64-byte files: index 1.1 MB for 0.2 MB of data, one-file change 50 ms. **1 000 000 9-byte lines: index 121 MB for 9 MB (121 bytes a sample), epoch 40-47 s**, a one-line change
  rewrites all 523 pages: group tiny lines before. 256 MB of random bytes as one sample: built 1.5 s, held whole in memory when read. 16 members of 16 MB: 1.0 s an epoch.

## Owner's supplementary items
- **DF212 field numbers in DF213 selections: done.** A selection of a table (`view open t=tree:TABLE`) now finds columns by field number or name mapping and shows them under current names in every file: footers are
  rewritten (schema names and paths), conditions on new names keep the right row groups (TestDF218Renamed: 20 conditions, 160 of 160 row groups with a row kept, against DuckDB), old names are refused. DF215's refusal is gone;
  its group test now asserts the new behaviour.
- **DF214 feeds for small scattered changes: done for the feed, reduced for publication.** Feeds of captures compare the two snapshot catalogs by structure (rows that differ only) instead of reading both descriptors, and a
  capture's commitment is cached by catalog root: 20 changes among 20 000 files in 200 partitions, **1.4-2.2 ms and 2 MB allocated instead of 33-47 ms and 42 MB** (raw/feeds.jsonl; 70 MB before the cache, feeds-before-cache.jsonl).
  Publication rewrote manifests of 5 000 files each; manifests of 250 files cut a scattered replace from 1.01 MB and 147 ms to 0.28 MB and 102 ms, at 1.22 instead of 1.01 MB for a first publication (raw/manifests.jsonl).
  **Left:** publish still lists both versions' files in full to plan its snapshot; a feed-driven publish is DF219's or later.

## Studied
WebDataset: its key rules are kept exactly (base_plus_ext, lower-case parts, `__*__` skipped), so its readers take the streams. Xet (Hugging Face): chunk-level dedup of files; it identifies bytes, not samples, which the
store's own chunks already do. Seneca (FAST '26): substitutes cached samples within an epoch, which keeps membership but not order; with exact plans a substitution would have to be recorded as its own plan (IDEAS.md).

## Limits
Compressed tars are not opened. A replaced shard or file is indexed again in full. Tiny samples cost ~120 index bytes each. A sample is read into memory whole. Older generations go with the tree's retention: DF219 should pin
the generations that runs used (`tree keep` or captures). Not served below an owner's address.

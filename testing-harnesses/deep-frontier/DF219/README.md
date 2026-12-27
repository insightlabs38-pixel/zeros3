# DF219: a run's corpus, checkpoint and arrays as one capsule that stays, moves and is proven

Integrator of DF216-DF219 (integration and gates: last sections). Baseline research/next 3d9d7c5f (DF212-DF215, engine 57fb5ab3). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback; lab readers PyTorch 2.16 (CPU), safetensors 0.8, zarr-python 3.5. Used: DF162, 178, 179, 205, 207, 208, 211 and the current source; PyTorch DCP as
exercised (its 2.16 page came back empty), the abstracts of Checkmate (NSDI 26: a checkpoint every iteration, by a shadow copy) and AITURBO (FAST 26: grouped plans of reads and writes). perf-book was not consulted.

## What was missing (cost map on the pin)
- A capture (DF179) names one instant of a run's trees and moves it, but **says nothing of what they mean**: a checkpoint saved again on other ranks is "changed", the order of samples is nowhere.
- **What a capture names could still go**: retention passes over it (DF207), but deleting a generation by number, or its tree, works and breaks the capture; nothing names a run that another depends on
  (the same gap as a workspace's merge base, DF208). Views (DF205) hold for at most a day and must be renewed.
- Restores give files, and checks of an application's own list; nothing compares what the files mean, and a different layout cannot be told from damage.

## What was built (zeros3.go 16zj5; OPERATIONS "Experiments")
`zeros3 experiment create|take|show|diff|samples|export|restore|check`. A capsule is a capture whose series also holds `experiment.json`, written in the same commit. No root format, store feature or route; captures' requests know it from version 4.
1. **Roles of tree members:** checkpoint (tensors named by SHA-256 of row-major bytes, layout and parts beside), corpus (samples as exact byte ranges of WebDataset tars, JSON lines or files; order of a list or of names; epoch E by SplitMix64 and Fisher-Yates from seed + E*golden), array (Zarr v2 and v3: metadata and encoded chunks), data.
2. **Two identities per part:** physical (files, sizes, digests) and logical (what the role means). `diff` says `same`, `layout` or `changed`, with tensors and samples kept, added and removed.
3. **Kept without a lease:** a capsule's members and the capsule it names as `-parent` refuse deletion by number and of their trees ("in use", naming the capsule), are passed over by retention, and `capture prune|delete` keep a parent. No derived index is needed.
4. **Availability:** `show` per part: record, root, metadata, data (`-verify` derives all again); `restore` checks the files it wrote against both identities, and only equal ones count. `check DIR` without a store.
5. **Consumers:** `samples` reads exact samples of an epoch from a store, an archive or a server (by the trees' S3 names), each checked; tensors and slices with `checkpoint cat` on the member's generation.
6. An unchanged member is taken over from the capsule before; shards and files are read in parallel.

## Lab (code/lab.sh, raw/lab.txt; one run, wall s)
pythia-70m (166 MB) as published, then the same state by `dcp.save` (another layout), then one AdamW step in three files; TinyStories' validation set as 22 WebDataset tars (21990 samples), then
without one shard, with a new one and one story changed; a Zarr hierarchy by zarr-python (the embedding, 404 chunks; a v2 array). code/make_data.py, make_arrays.py.

| | here | control |
|---|---|---|
| capsule of 283 MB (first) | 2.15 (1.7 offline) | capture alone 0.02 |
| next capsule: layout changed, corpus changed | 2.2; unchanged members 0 | - |
| store growth for capsule 1 | 2.6 MB (lists of files and samples) | - |
| archive of capsule 2 | gzip 1.9 s / 211 MB; lzma 120 s / 190 MB | tar.gz -1 with sha256sum 9.4 s / 198 MB |
| restore from it, checked | 1.8 | untar and sha256sum -c 2.6 |
| to an empty second server (send) | 0.94 for 268 MB | - |
| first usable read there | first sample 0.038; 4096 embedding rows 0.037 | full archive and restore 2.9 |

- `diff` of capsules 1 and 2: checkpoint `layout`, 94 tensors kept; corpus 20989 samples kept, 1001 added, 1001 removed (exactly what make_data did); arrays `same`. The tuned run: 92 kept, 2 changed.
- **Independent readers agree:** PyTorch (`dcp.load` and safetensors) gives all 94 tensors of the restored capsule with the recorded digests; Python's tarfile cuts the same 21990 samples, and the permutation in
  code/expreader.py gives the same membership and sequence, and the same first samples of epochs 0 and 1 as `samples -list` on the second server; zarr-python reads both arrays. Rows read from server 2 equal PyTorch's.
- Kept: `tree retain -keep 1` of the checkpoint deleted nothing (both generations named), `tree delete -gen 1` answered in use, `capture prune -keep 1` kept capsule 1 as the tuned run's parent. After deleting
  `plan-cache/` and dropping the page cache, `show -verify` found all parts verified.
- **Measured negative:** LZMA costs 60 times gzip's time for 10% less; `export` defaults to gzip. Hashing one 166 MB file is serial (0.53 of the 1.7 s).

## Proof (raw/tests.txt)
`TestDF219Capsule|Kept|Restore|Record|Race|Server`, `FuzzDF219Shards`: identities against the fixtures' bytes, epochs, diff counts, refused roles (incomplete group, wrong kinds), retention and deletion
by number, by tree and by prune with a parent, after reopen and collection; archive into a store that has only it, layouts that differ in meaning or not, flipped bytes and lost files; records of older
builds; on a server and for owners (a parent of another owner is refused); deletions and retention beside 12 capsules under the race detector; 60 s of fuzzing of shards.

## Limits
- Elements of arrays are not decoded (DF217's), nor rows of Parquet; a checkpoint whose parts give no shape is refused, not described.
- A capsule takes the newest generation of each tree, as a capture does. Builds before DF219 delete what capsules keep by number.
- One server; a capsule on two servers is two copies, each kept by its own.

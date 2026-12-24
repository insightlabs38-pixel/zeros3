# DF162: checkpoints stored once, whatever their layout

Contributor slot 3 to DF163, which integrates and runs the gates. Pin research/next a09ef74d (engine 6e979bc3). Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. MB = 10^6 allocated bytes.
**Outcome: `zeros3 checkpoint` keeps a checkpoint of many files as one atomic generation, byte for byte, and a copy of a stored state in another layout (files, order, number of
ranks, mesh) costs 0.1-2% of its size instead of 2-62%. States that differ gain nothing.** "Atlas" E2/R7/F2/G1 is in no branch; F44, F45, DF110, DF116 and DF150 were used.

## What was missing (measured on the pin)
Content-defined chunks already find tensors that move whole: regrouping files costs 3-5%, all of it at tensor edges. They find nothing of a matrix split by columns (attention output and MLP down
projections, a quarter to a third of a language model): each rank holds a few hundred bytes of every row. A second layout cost 19-34% on the development states. An offline repack finds part of it
again, for 21-30 CPU s per 280-340 MB, after everything was sent and stored. Cutting chunks at tensor edges would not help with columns, so it was not built.

## What was built (zeros3.go, section 16zb)
1. **Woven extents.** An extent of a file tree (DF150) can be strided runs of stored chunks: lanes of (run, stride, start) over a list of chunk ranges in the row itself. A pattern of a pattern is
   resolved to the original chunks, so nothing chains, and the generation it came from can be deleted. Roots, gc, repack, bundles, archives (with their Python reader), protection domains and
   read-only opens see an extent that names several chunks.
2. **Declared layouts, inert.** Safetensors and its index, `.metadata` of PyTorch distributed checkpoints, torch.save zips. Pickles are decoded to data; nothing in them can run.
   Coordinates only propose where bytes may be; each proposal is **read back through the ordinary reader and compared** before it is stored, so a false declaration costs time, never a byte.
3. **Groups.** `save` publishes all files at once or none. Missing files, cut files and tensors with missing parts are refused, or kept with `-partial` and reported by every reader from the files themselves.
   `restore` gives the files; `cat` and `extract` read tensors or boxes of them by name from any layout. S3 semantics are untouched.
4. **Restore.** Ranks that weave the same matrix are written in one pass over it.

## Results (held out; plan and engine fixed before the data was fetched: code/HOLDOUT.md, raw/holdout1.txt; every file of every generation compared with its source)
Six layouts of one state as six generations: 1 file, 8 ranks, DCP on 3 ranks and on a 4 x 2 mesh, DCP's Safetensors on 3, 4 files.

| state | first | each further one, pin | here | all after repack, pin | here | one layout alone | repack CPU s |
|---|---|---|---|---|---|---|---|
| Qwen2.5 layers, bf16 | 149.4 | 4.5-69.0 | 0.13-0.96 | 196.9 | **101.3** | 100.4 | 60 / 14 |
| pythia-160m, fp16 | 329.7 | 8.4-143.2 | 0.40-2.06 | 491.1 | **272.9** | 271.9 | 145 / 45 |
| ResNet-50, fp32, 4 axes | 102.7 | 5.5-66.4 | 0.44-2.12 | 237.8 | **87.2** | 86.1 | 64 / 14 |
| random bytes, same shapes | 102.7 | 6.3-67.2 | 0.44-2.12 | 288.4 | **103.6** | 102.7 | 30 / 4 |

- Incremental bundle of a new layout: 0.1-1.8 MB (pin 46-92). Saving one: 0.34-0.97 of the pin's CPU, peak memory 80-159 MB (pin 116-189).
- pythia-31m, next step on the same ranks: 61.5 MB in both arms, CPU level. The same step on another mesh: 0.80 against 12.7 MB.
- Development run with AdamW state (raw/dev.txt): DCP save with an exported model beside it 164-168 against 170-174 MB; restart on another mesh 1.7 against 31.8 MB.
- PyTorch's own `dcp.load` of a restored group, and `extract` read by safetensors: all 320 tensors equal in every bit.
- Reads (raw/reads.txt), woven against ordinary, p50: 4 KiB 0.007 / 0.003 ms, 64 KiB 0.032 / 0.013, **1 MiB 2.5 / 0.18 ms**: one of 8 ranks reads 8 times the bytes.

**Bounds missed.** The 4 x 2 mesh of ResNet-50 and of random bytes cost 2.03% (bound 2%): zip headers of its many small parts. A warm restore of 8 ranks took 1.71 times the pin's (bound 1.5), which led to
4 above. Second set, fixed before it was made (raw/holdout2.txt; other layers, 6 uneven ranks): new layouts 0.39 and 0.81 MB against 67, warm restores **1.19 and 1.16 times** the pin's.

## Limits
- Only equal bytes are shared: not consecutive steps, not casts, transposes or fused tensors. Parts may be cut along one axis, or two; other cuts are stored as any file is.
- A missing rank is not noticed when no file says how many there are (one Safetensors file per rank without an index; the last parts under DCP's Safetensors writer). Their tensors are not assembled either.
- Offline store only, as `zeros3 tree`; a group is read twice on the host (metadata, then content). Memory of a restore is 30-45 MB higher (64 MB of buffers at most).
- Crash cuts are at hooks. Power loss, checkpoints beyond 0.7 GB and more than 8 ranks were not tested. All numbers are of one VM with a page cache.

## For DF163
- Taken: section 16zb, extent kind 4, file tree root version 2, store feature `treeweave`, archive feature `woven` and row `"w"`, command `checkpoint`. Trees without woven extents are written as before.
- Anything that reads extents must use `ftExt.chunks` (all chunks) or `ftReadExtents`, never `e.sum` alone, and `trim` after cutting one. Copying a row copies the reference; set `t.woven` when a writer
  takes rows from elsewhere (`mapRange` does). A group is one tree generation: its identity is the root's commitment, its closure that of the root.
- Changed outside 16zb: `ftDecodeExtent`, `cut`, `mend`, `uncommitted`, `ftParseEdges`, `ftNeeds`, `Check`, root codec, `SyncDir` (hook), `Export`, `archivePlanner.tree`, archive text and Python
  reader. `df150Decode` in the DF150 tests counts woven sources. Regenerate source map and `rgProducerSource`. Times of the 11 new tests: raw/tests.txt.

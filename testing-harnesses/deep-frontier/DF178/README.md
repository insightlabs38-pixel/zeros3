# DF178: checkpoints read where they are used, and restored by what differs

Contributor slot 3 to DF179, which integrates and runs the gates. Pin research/next 6aa24f04 (DF172-DF175, engine f08b0fa8). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, PyTorch 2.16 CPU, loopback. "Atlas" E2/F1/R7 is in no branch; DF110, 119, 134, 150, 162, 163, 172, 175 and the source were used.

## What was missing (cost map)
- DF162's groups could be read offline only. On a server the one way to their files was `compose`, which copies them into objects and
  stores what DF162 had saved: 19-22% of a Qwen state again per layout, 43-63% of a ResNet's. The other was to move the generation into a second store on the host.
- `restore` wrote everything, whatever was there.
- PyTorch's readers fetch stored pieces whole. Ranks that cut otherwise get 1.8-3.1 times their shards.
- **The native client of the AWS CRT (C++), and so the Run:ai streamer, got 403 for every object**: it sends the whole URL in the request line
  to a custom endpoint, which RFC 9112 has servers accept. Not known before; fixed for all S3 requests.

## What was built (zeros3.go, section 16zg; no format, store feature or stored state)
1. **S3 names.** `tree-UUID-GEN` is a read-only bucket: list, HEAD, GET with ranges and conditions. The original bytes, for readers that know nothing of ZeroS3.
2. **Tensors by coordinates**, `/_zeros3/v1/checkpoint` and `cat`, `extract -boxes`, `status`, `tensors` with `-endpoint`. Boxes out of any layout, as a new
   Safetensors file. Derived, and never under the names of 1.
3. **`restore -endpoint | -have DIR | -update | -files RE`.** The client reads the generation's map over DF163's root transport, so it has every chunk's digest. Maps
   read backwards say which bytes of which chunk the host's files hold; the ranks of one layout together give whole chunks back. Only
   bytes that match a digest count. The rest is fetched, a lost rank's share of interleaved matrices as ranges that the other ranks then prove. Files found whole are
   linked, and the directory appears at once by exchange. A cut run serves the next.

## Results (held out, code/HOLDOUT.md; every file and shard compared; raw/holdout.txt)
Restores over 1 Gbit/s. "Pin": transfer into a store kept on the host, then export. Final engine, blob 9a333359 (medians of 2-3 rounds):

| state | case | received MB, pin / new | wall s | host CPU s | written on the host MB |
|---|---|---|---|---|---|
| Qwen2.5, 8 layers and embedding, 511 MB | nothing on the host | 511 / 511 | 5.02 / **4.43** | 4.15 / **1.46** | 1023 / **511** |
| | another layout is there (3 cases) | 0.8-1.7 / 1.1-6.1 | **0.55-0.62** / 0.80-0.87 | **0.9-1.1** / 1.2-1.4 | 512 / 512 |
| | nothing changed | - / 5.5 | - / 0.32 | - / 0.91 | - / **0** |
| Qwen2.5, 8 other layers, 239 MB | one of 3 ranks (80 MB) lost | - / 87 | - / 1.02 | - / 0.81 | - / 80 |
| | only that rank wanted | - / 84 | - / 0.76 | - / 0.24 | - / 80 |
| pythia-70m, 282 MB | next step, all differs | 282 / 282 | 2.59 / 2.59 | 2.23 / 1.13 | 564 / 282 |
| | last of 6 layers differs | 0.6 / 13.4 | 0.28 / 0.49 | 0.46 / 0.85 | 282 / 282 |

- **A host that keeps a second store receives as little or less, and faster.** The gain here is that it needs none: half the disk, half the writes, and it starts from files a job wrote itself.
- The pin's 0.6 MB in the last row: its store had both steps, the new restore only the first.

Jobs of 4 and 2 x 2 real processes, `dcp.load` from a checkpoint of 3 ranks (every shard equal in every bit), bytes over loopback per byte of shard:

| | S3StorageReader (AWS) | FsspecReader | boxes, a StorageReader of 30 lines (code/dcp_job.py) |
|---|---|---|---|
| Qwen2.5 | 2.6-2.8, 1.4-1.5 s | 2.0-2.1, 1.3 s | **1.00, 0.8 s** |
| ResNet-50 | 2.2-3.1, 0.7-0.8 s | 1.8-2.3, 1.1-1.2 s | **1.01, 0.4-0.5 s** |

A small box out of 8 ranks arrives 0.1 s after a server's start, then in 7-10 ms, against 0.7 s for the whole restore. Memory of a restore 80-146 MiB, its
mapped output included; replacing a rank of 64 MB took 61 MiB of space for a while, another layout the size of the state.

Run:ai's streamer reads all tensors of both states exactly; on the pin it reads none, from plain buckets either.

**Bounds.** One missed: a cut restore of ResNet-50 fetched 1.15 times what was missing (bound 1.1): requests under way are lost. The first engine (e71387c4) took 3 times the pin's CPU to rebuild
from host files. Chunks are now written when they are proved, instead of read and hashed again; the second set was fixed before that engine ran on it: 1.1-1.9 times.

## Costs and limits
- Chunks are fetched whole, up to one (some 100 KB) more for each tensor: 1% of the Qwen state, 3% of the ResNet, even if nothing changed.
- With `-files`, ranges of interleaved matrices are proved by nothing but the server (`unproven_bytes`); 16-34% of such a rank. A complete restore has none.
- A GET under S3 names gives 0.96-0.99 of an ordinary object's MB/s for 1.1-1.2 times its CPU; from an interleaved rank 0.4 of it, for 3 times (raw/reads.txt).
- Other tensor values, casts and transposes share nothing. Boxes of parts cut along three axes are refused (DF162's limit).
- `-update` trusts that nothing else writes to the directory. `-have` copies unless the file system clones. One VM, up to 6 ranks and 0.65 GB; power loss not tested, cuts are at hooks.

## For DF179
- Taken: section 16zg, route `/_zeros3/v1/checkpoint`, bucket names `tree-UUID[-GEN]`, discovery `tree_objects`, attribute `user.zeros3.generation`, directories `.zeros3-restore-*`.
- For a capture and recovery command: `restoreTree(ctx, treeRestoreConfig)` over a `treeSource` (`treePeer`, `treeStore`); `Check` runs before publication. Saving to a running server is not here.
- Changed elsewhere: `splitRawRequestURI`; `Export` split into `layOut`, `settle`, `finish`; `Extract` and `Write` over boxes, read ahead; `ftReadWovens` uses `ftWeave.runs`; `writeListPage`;
  `keepRootHold`. One line added to srcmap.py. **Source map lines and producer stamp are not regenerated.**
- Tests: raw/tests.txt.

# MA11: checkpoint hashing, strict replay and batch allocation

**EFFECTIVE.** Read 19916–21930 on Q1-tested source `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. Four isolated patches, no format/default changes. [Method](METHOD.md) · [Exact and raw](raw/).

| Mechanism | Measured native outcome | Disposition |
|---|---|---|
| Limit checkpoint-prefix hash scratch to bytes still missing | 8 KiB remainder with reused blocks 1,049,466→9,048 B/op and −82.7% paired median; fully covered prefix 1,049,243→240 B/op and −97.6%. Uncached long prefix shows unchanged allocation and no stable wall change. | PATCH_READY; never skip an unproven prefix. |
| Decode strict archived timestamp directly | One allocation removed per input: UTC 896→864 B/op, offset 1,072→1,024. Timing −2.7%/−3.6% median and noisy; no throughput claim. | PATCH_READY as a small allocation fix on the pinned Go parser. |
| Delay prune survivor copy until the first matching ID | No-match 4,096-version row 32,819→51 B/op and −15.2% paired (all five faster); actual removals preserve allocation profile and timing within noise. | PATCH_READY; applies to stale or already-removed IDs. |
| Carry one combined namespace key across root prepare/apply | 16 overwrites 88,240→65,754 B/op, 309→261 allocations. Fresh 16-key batch 58,230→43,428 B/op, 160→128 allocations. Wall gains inconclusive (paired ranges include no gain), so not a throughput claim. | PROMISING_NEEDS_VALIDATION on signed traffic and realistic key lengths. |

The measured hash fixture used 1 MiB blocks to fit multiple workers into a small file; the engine's production 16 MiB hash unit is untouched. Prior blocks are reused only under the existing exact binding conditions. Time.UnmarshalText and JSON's dequoted path use the same strict parser in the pinned Go toolchain; 800 canonical UTC/offset payloads were compared with encoding/json. The prune candidate leaves live history slices immutable until apply. The direct root benchmark preserves actual fsync but excludes upload, manifest publication, and network. Keep measured allocations and end-to-end effects separate.

All five isolated builds pass four model tests: exact SHA on reused and whole prefix, archive decoding, duplicate/no-op prune, and same-key batch sequence/history. All exact diffs independently reapply. A separate four-patch interaction build passed 18 affected tests, including committed replay and group fsync/failure, checkpoint hash/legacy replay, prune, compact PUT upgrade and fast JSON parity. No full suite, signed throughput, or power-loss claim. Five alternating interleaved pairs, Go 1.27.0, GOMAXPROCS=4, Linux/amd64 EPYC 9V74.

Reproduce: `bash code/run.sh REPO /path/to/go FRESH_SCRATCH` then `bash code/integration.sh REPO /path/to/go OTHER_SCRATCH hash archtime prune commitkey`. [Code](code/) · [Patches](patches/) · [Paired results](raw/summary.tsv).

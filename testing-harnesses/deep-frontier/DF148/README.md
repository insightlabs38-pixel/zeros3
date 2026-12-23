# DF148: extents and patched map nodes for sparse volumes

Contributor to DF151, which integrates and runs the gates. Pin research/next 1fc9e1f7 (engine de6605d6). Own engine: blob 712fa3e6. It replaces the
map of DF140's volumes in place (section 16z); there is no second storage mode and no new switch.

## What changed
1. **Extents.** A map row names a block range and the part of a chunk that holds it. Long writes become chunks of up to 64 KiB, scattered blocks stay
   single. An extent ends where a block's content says so, and after a block that ends in zeros, without those zeros: the way files end in an image.
   Overwriting part of an extent copies nothing. Rewriting a range with few changes stores only extents around the changes.
2. **Map.** A node of any level holds rows while they are few (256). A small change is stored as a patch: the changed rows and the full node's digest.
   What a patch replaced in its base is not live through it. A full overlay folds its densest quarter per commit, not all 4096 rows at once.
3. **Objects.** `volume import-object` maps an object's own chunks and stores only blocks that lie across two of them.
4. **Slack.** A fold that leaves at most 1/4 of an extent mapped stores that rest again; `volume compact` does it for a volume, skipping shared chunks.
5. **Audit.** A scheduled mark re-reads about 2048 map nodes, not 1/8 of the map; the turn gets longer. Counts keep everything live meanwhile.

## Results (one 4 vCPU VM; plan fixed first in raw/frozen.md; full tables in raw/)
**Scattered writes**, 256 random blocks (1 MiB) per commit, fully mapped volume of single blocks (raw/scale.txt); synthetic:

| pin / DF148 | 4 GiB | 16 GiB | 64 GiB |
|---|---|---|---|
| map bytes per commit, KB | 506 / **90** | 680 / **108** | 985 / **115** |
| commit wall p95, ms | 58 / **24** | 80 / **23** | 114 / **30** |
| commit CPU mean, ms | 9.0 / 10.6 | 10.3 / 11.5 | 13.9 / 14.0 |
| idle mark CPU, ms (raw/mark.txt) | 22 / 16 | 114 / **21** | 407 / **29** |

One-block commits are unchanged (0.4 ms, 200 bytes of map).
**Held-out histories**, medians of 3 interleaved rounds, pin A/A beside them (raw/hold.md). Every generation is exact, `verify -deep` clean:

| pin / DF148 | ext4 Django | ext4 matplotlib | SQLite matplotlib | random, incompressible |
|---|---|---|---|---|
| settled MB, all generations | 28.6 / **20.8** | 50.5 / 48.6 | 50.9 / 46.8 | 22.2 / 22.1 |
| settled MB, head only | 15.8 / **13.3** | 45.4 / **36.0** | 43.9 / 39.7 | 21.0 / 21.0 |
| before settling, MB | 131.8 / **110.3** | 109.6 / **94.9** | 117.7 / 116.2 | 21.8 / 21.8 |
| commit CPU, ms (A/A) | 221, 199 / 221 | 123, 106 / 107 | 109, 115 / 121 | 82, 69 / 73 |
| 64 KiB, 4 MiB block objects, settled | 31.7, 27.8 | 55.3, 49.1 | 121.6, 194.4 | 43.3, 72.4 |
| qcow2, unsettled MB / CPU ms | 183 / 840 | 127 / 320 | 464 / 3070 | 326 / 2070 |

**Sharing** (raw/share.jsonl), MB added, pin / DF148: Go 1.24.4's files as objects after its image: 113.4 / **74.8** (sympy 31.2 / **19.7**). A volume
from an image object: 146.0 / **4.8** (37.7 / **1.4**). F46 found no sharing because chunks held the zero padding of file tails.
**Alignment** (raw/dev.txt), two Go images built apart: single blocks 194 MB in 47341 chunks, fixed 64 KiB 285, content cuts 237, with file tails
**170** in 18475. Fixed alignment loses the sharing between images; cuts at file tails beat single blocks.

## Claims of the plan
Met: 5.6 to 8.5 times fewer map bytes, lower p95, commit CPU within 15%, import CPU not above, idle mark 14 times cheaper at 64 GiB, all exact.
**Not met:** at least 10% less settled on every ext4 and SQLite trace. With all generations kept, matplotlib saves 4% (ext4) and 8% (SQLite).

## Costs and limits
- A random 4 KiB read verifies the whole extent: cold p95 0.19 to 0.27 ms instead of 0.11 to 0.16, warm p95 0.03 to 0.07 instead of 0.01.
- On the 4 GiB full volume 256 random writes cost 17% more CPU in the mean (10.6 instead of 9.0 ms), at 64 GiB the same.
- A full scan of a heavily patched map takes 1.5 times the CPU (6.0 instead of 4.1 s at 64 GiB): each patch reads its base too.
- Filling 64 GiB with repeated data took 1 to 9% more wall time; with extents switched off, 25% more.
- With unread slack kept by older generations or by overlay rows, a volume can hold more than it maps. `compact` found nothing worth doing on the
  held-out traces and 10% on the development SQLite trace; in the worst case tested it frees 42% (14.8 to 8.5 MB).
- Files above 16 KiB are not shared between images and objects: object chunks end at any byte. Trees depend on history, so equal content reached
  in different ways may have different maps.
- 32 and 128 KiB extents: 32 reads faster and compresses worse, 128 the reverse; differences of settled size within a few percent change sign by trace.
- A damaged node is found within a longer turn (at 64 GiB of scattered blocks 256 marks, not 8), or by `verify` and explicit passes at once.
- The CLI still needs an offline store. Crash tests cut the process at hooks; power loss was not tested.

Tests: raw/tests.txt. 31 named tests in both storage modes (9 and 11 s), 6 under the race detector, decoder fuzzing, 13 planted defects all caught.
**No gate was run.** `TestDF45ProducerIdentity` fails here until the producer stamp is regenerated (no producer sum changes).

## For DF149, DF150 and DF151
- **API.** Everything DF140 exported keeps its meaning. New: `VolumeImportObject(bucket, key, geometry)`, `VolumeCompact(volume, minLivePercent)`,
  `VolumeCommitStats.Unchanged` and `.Restored`. `BlocksNew` now counts chunks, not blocks.
- **Rows.** `volRow{start, n, sum, clen, off}`: cut only with `part`, read lengths from `bytes()`; blocks past the chunk's end read as zeros. A tree that
  maps files can use such rows over object chunks (`knownPresent` first, then the row; see `VolumeImportObject`).
- **Liveness.** `volParse` lists chunks with their lengths, a patch's base among them as a chunk, not as a node. A new root kind needs no change there.
- **Assigned.** Store feature `volextents` (set by the first root of format 2, kept by `authority revert`), root version 2, magics `ZVN2`, `ZVR2`.
  Format 1 is read, forked and bundled unchanged; its next commit patches its nodes. The bundle format is unchanged and carries either root.
- **Derived data.** Regenerate the source map and `rgProducerSource`. Six new tests have no recorded cost (times in raw/tests.txt); the pin was at
  9.8% of the 10% allowed. `chunkRootMembership` is `queryChunkRootMembership` with a predicate for the caller's own roots.

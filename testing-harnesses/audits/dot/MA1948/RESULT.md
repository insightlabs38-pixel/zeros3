# MA1948: Reuse B7 extraction workspaces

For a single in-memory scan part, use its original cap directly;
avoid worker setup and copying its sole slice before normalization.
For streaming large objects, retain one read scratch across a
serial pass. Sampled positions, levels and B6 sketches match.
Four rotated repetitions per condition.

| Control | Compiler SSA stock / candidate | net/http stock / candidate |
|---|---:|---:|
| 480 small objects, CPU ms | 24.33 / 17.65 | 29.23 / 16.81 |
| 480 small objects, allocated MB | 3.22 / 2.21 | 3.15 / 2.17 |
| Three file-backed 33 MiB objects, allocated MB | 4.69 / 2.57 | 4.69 / 2.57 |

Streaming CPU changed by less than 2%; no speed claim for that
path. Output equality also held for 0, 1, 31, 32, 257, 1 MiB and
1 MiB+1 byte inputs when ReaderAt returned repeated short reads.

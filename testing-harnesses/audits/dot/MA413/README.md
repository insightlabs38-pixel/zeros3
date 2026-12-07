# MA413: do not prefetch 16 MiB for a single stored ZIP span

**Selected in the closed-DF48 audit overlay.**
When the requested range overlaps exactly one ZIP stored segment, its output bytes already are the semantic plaintext. The ordinary stored-segment function makes one direct body read of the requested span, so do not insert a read-ahead allocation/copy. No change for deflated chunks, ranges crossing a seam, multiple segments or whole-archive proof.

| 22 MiB stored segment | Requested | Previous body read | Direct |
|---|---:|---:|---:|
| Near start | 4 KiB | 16 MiB | 4 KiB |
| Middle | 4 KiB | 13 MiB | 4 KiB |
| Near tail | 64 KiB | 128 KiB | 64 KiB |
| Crossing into next segment | 4 KiB | 309,248 B | 309,248 B |

All slices and original archive digest match. A short requested body read still fails. The isolated native artifact uses a real temporary body file and protocol reader; these are body-request bytes rather than physical disk or network stats. Explicit local validation of the byte range does not require reading unrelated contents of a stored member. Use the pinned chain and MA414 final gates before transferring. No index or wire changes.

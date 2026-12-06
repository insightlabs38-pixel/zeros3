# LR138: Native sealed segment bundles improve cold verification locality

**PROMISING, offline only.** Pack the same compressed files byte-for-byte,
keeping digest and index contracts. Both fixtures have 36 native segments.
An independent test checks every inner hash, descriptor hash and segment
index. Paired full/scatter and cold/warm cells match the same exact bytes.

| Actual ext4 fixture | Loose allocation → 12/file | Full cold proof, 1 worker | Full cold proof, 4 workers |
|---|---:|---:|---:|
| Small segments, 161 KB logical | 225,280 → 167,936 B | 4.49 → 0.72 ms | 1.48 → 0.55 ms |
| Mixed segments, 690 KB logical | 749,568 → 700,416 B | 5.00 → 1.49 ms | 1.82 → 1.41 ms |

Full proof opens 36, 9, 3 or 1 file(s) at widths 1/4/12/64. Cold
means FADV_DONTNEED on local backing files only; device traffic and
filesystem metadata reads were not directly measured. Warm whole-proof
gains were smaller (mixed 4 workers, 0.41 → 0.29 ms at width 12).
The 704 timed trials are digest/index kernels, not full StoreOpen.

Policy model makes the tradeoff explicit: 12/file would strand all
449,097 expired logical bytes on the mixed quarter-spread pattern if only
whole-file deletion were allowed. On an isolated scratch copy, punching
aligned dead ranges reclaimed 409,600 allocated bytes while every survivor
kept the exact digest. On tiny scattered segments it reclaimed just
36,864 of 73,737 expired bytes. Allocated-byte deltas include ext4 effects;
they do not imply safe or supported pruning of native sealed logs.

Start with ~12 segments per offline pack when there are many short immutable
segments and all belong to one retention epoch. Do not ship a format:
most stores may have much larger segments, the full-open benefit is not
measured, and live recovery needs immutable locator binding, crash-safe
publication and reader leases before considering retirement or hole punch.
See [full papers](SOURCES.md) and [reproduction](REPRODUCE.md).

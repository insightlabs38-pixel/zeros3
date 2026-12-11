# LR541: bound transaction scan I/O coalescing

Current DF77/78, actual unsealed J1 segment indexes and authenticated
unit counts. Three legitimate signed/readable store shapes. The
stock reader checks a four-byte marker per candidate record and
then requests each complete unit. Merge its intervals with a
32 KiB window and up to 128 bytes of intervening space.

| Active segment mix | Authenticated units | Stock requests / modeled | Stock bytes / modeled |
|---|---:|---:|---:|
| Deduplicated small bodies | 2,048 | 6,144 / 21 | 462,848 / 684,124 |
| Mixed bodies | 256 | 947 / 189 | 58,832 / 85,847 |
| Wider bodies | 80 | 328 / 118 | 18,534 / 24,425 |

The model already knows each verified unit location; actual reads
cannot assume that knowledge. Report counts of file ranges and
bytes, not physical disk reads or measured latency. This exposes a
tradeoff: the candidate may save calls while reading 32–48% more.
Do not default it without a real bound, fallback and exact proof.

[PolarStore, FAST 2026](https://www.usenix.org/conference/fast26/presentation/hu)
is a useful counterpoint: avoid read amplification with better
log locality. It does not establish a win for coalescing this store's
mixed data and metadata.

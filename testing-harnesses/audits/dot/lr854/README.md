# LR854 · Would retained-version point lookups justify an offset roster?

[LIT/LIT+ (VLDB Journal 2026)](https://link.springer.com/article/10.1007/s00778-026-00968-6)
budgets past and current versions separately. [TVA (PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p2536-li.pdf)
reuses version metadata across overlapping queries. Here, an
offset roster would need the *same checked immutable row identity*;
it could not bypass page integrity or survive a replacement generation.

This model matched 60,000 lookups. Charging both scans and roster
assembly, the 256 KiB model used 5% of baseline record-work on hot
repeats, 29.5% with fast generations, and 45% on rotating hot sets.
Uniform paths used 115%; small histories sensibly never admitted.
These are operation counts and idealized packed charges, not native
CPU, reads, or Go heap measurements. Do not add a general cache.
Test the checked, no-index projection in MA3108 first.

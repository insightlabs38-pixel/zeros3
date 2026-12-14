# LR878 · Small-frame space savings depend on the optimizer workload

Census of actual synced ext4 cache files after cold and warm graphs
over 36 verified Three.js and 120 Vue path versions. All 1,134 loose
cache frames passed stock key/CRC checks; both warm graph digests
and current contents matched, with 169 and 497 option hits and
zero warm re-encodes.

| Corpus | Loose allocated | Pack up to 512 B | Up to 1 KiB | Up to 4 KiB |
|---|---:|---:|---:|---:|
| Three.js | 6,062,080 B | 4.3% less | 4.4% less | 5.4% less |
| Vue | 5,619,712 B | 30.1% less | 39.7% less | 43.9% less |

These are estimated replacement occupancies using measured inputs,
one 41-byte index row per frame, group header, and 4 KiB rounding.
No measured grouped write or read from this census. Three.js is
dominated by already-large feature and option files; Vue has 497
option entries, many small enough to pack tightly.
The LR873 small archive experiment does not justify a universal
default. A follow-up tests the predicted occupancies against actual
synced containers and uses current allocated bytes, not filename
kind alone, to decide if the difference warrants further work.

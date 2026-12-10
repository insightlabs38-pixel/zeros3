# MA1006: two-thirds compact occupancy reaches both executable types

Tested the exact same compact layout, ordinary parser fallback and 96-probe bound at three loads, with the incumbent cache charge fixed. All 4,200 timed native signed ranges matched on MA999's twenty native roots. The two original executable inputs each had ten distinct provenance-tail roots; this is a cache diagnostic, not twenty independent binaries.

At 80% and 75%, every PE roster fell back to the Go map while all ELF rosters fit. At two-thirds occupancy all twenty used the flat lookup. At 20 MiB budget all stock/compact roots were resident; with the same charged bytes the post-GC heap delta was **4.55 → 1.83 MB** (−60%), and request allocations went **38.79 → 36.08 MB** (−7%). At 5 MiB budget retained count and parse counts were unchanged; allocation was **55.30 → 44.45 MB** (−20%). These are operation allocation and heap measurements, not RSS or disk bytes.

Fresh 2 MiB medians were close to stock and no repeatable tail difference cleared the A/A spread. Select only the two-thirds same-charge layout for independent clean qualification (MA1010); leave the more aggressive charge as a separate MA999 experiment.

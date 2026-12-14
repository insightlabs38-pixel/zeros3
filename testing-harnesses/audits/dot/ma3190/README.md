# MA3190 · Do not promote the metadata decoder scratch changes

Keep the hash-only portable identity read fixed. Compare exact-sized
prefix-key copy, one slab per leaf's decoded objects, and both, against
the existing decoder. Two balanced fresh pairs per combination used
CMake/curl/libarchive paths and 96 real manifests per store. All 24
processes matched 448 signed replies each (10,752). The treated
libarchive race run checked another 448. Namespace layout, order/limits
and portable frame regressions also passed.

| Arm | CMake open alloc / CPU | curl | libarchive |
|---|---:|---:|---:|
| Exact-size keys | 1.060× / 0.849× | 0.915× / 1.227× | 0.828× / 1.183× |
| Leaf object slab | 1.190× / 0.834× | 1.004× / 1.025× | 1.003× / 1.134× |
| Both | 1.013× / 0.905× | 0.997× / 1.164× | 0.909× / 1.538× |

Live heap stayed effectively unchanged. Allocation readings include
forced-GC measurement overhead; phase timing showed large same-arm
variance on CMake and curl. The combined treatment nevertheless
slowed both libarchive opens by about 54%; curl also lost in both
CPU pairs. Exact keys alone gave repeatable libarchive allocation
savings but not a repeatable CPU improvement. No default change.
Keep the fused treatment separate from MA3192's repeat-open reproof.

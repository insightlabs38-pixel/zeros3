# MA1621: distinct rosters can share verified leaves during replay

Layered on MA1622's root memo in both arms. Proposed replay-only
cache for up to four verified leaf tuples, keyed by digest and
expected row count. A repeated sighting admits a leaf; unique
leaves do not allocate additional copies. The cached refs own
a leaf-sized shallow copy, not the parent roster backing array.
The current root still checks every leaf's place, final size and count.

Five interleaved pairs over 32 native roots per series; all
1,280 decoded rosters exact. Synthetic reference rows, real verified
content-addressed page files. Unique and same-root controls show
unchanged reads and allocation. For distinct roots with two shared
leaves, reads fall 128 -> 68 (60 hits). Allocated bytes change
7.51 -> 5.46 MB for first-leaf edits and 7.51 -> 2.40 MB for
last-leaf edits; first-leaf CPU noisy, so require actual signed
multi-leaf uploads before selecting.

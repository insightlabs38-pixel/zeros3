# MA74 phase A

Native IQ3_S initialization sorted 512 neighbors (distance and stable grid
order) for every missing lattice point. An exact integer histogram over at
most 197 squared-distance buckets selects the first three populated levels
and preserves original point order. Both candidates yield 28,317 neighbor
values and the same complete table SHA-256
`5274e281861b4ced719fb95b1a2192c067ee5c7a02c024eae98c243f3a728758`.

In three alternating cold trials, median 167.8 ms became 9.7 ms and
15,121,440 allocated bytes became 240,608. Both versions passed the 271
preexisting llama.cpp C-oracle hashes (175 strict and 96 FMA), exhaustive
half decoding and midpoint checks, and the independent neighbor table
oracle. These are measured cold init costs, not whole model quantize speed.
Next are independently measured importance matrix, IQ4 and K-row ablations.

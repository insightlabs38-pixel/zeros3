# MA3211: Bounded multipart pages on DF95/96

Engine 91e3bd42ebb8031a72da47dfe7cad35f81a1bf8c on e2a62797;
verified forward and inverse. Keeps the existing storage and lock
model. Part pages use bounded numeric/bitmap selection on wide
in-domain maps; small or historical out-of-domain cases retain the
sort. Upload listings discard tuples at or below the same compound
cursor under the same snapshot, before sorting. No first-page heap.

Thirteen focused and five race groups passed, including signed page
cursor/group, restart, overwrite, 1,200-upload traversal and concurrent
publication. Fresh producer stamp and both Linux builds passed.

Three-repeat method medians (not signed or WAN):
- Dense 32 of 10,000 parts: 1.04 ms to 1.01 µs, 82,176 to 256 B/op.
- Late 1,000-part page: 348 to 32 µs, 90,112 to 8,192 B/op. Tiny
  eight-part control retained both allocations and similar time.
- Flat late page at 65,536 uploads: 62.5 to 11.5 ms, 2.79 MB to
  90 KB/op. Grouped late: 52.9 to 14.1 ms, 2.78 MB to 425 KB/op.
- First upload page still retains all tuples: 46.1 vs 50.6 ms medians,
  same allocation volume and overlapping noisy samples. Prefix-late
  used fewer bytes but did not establish a time win.

These method measurements and synthetic roster scope are distinct
from MA3214's signed mixed-pressure test.

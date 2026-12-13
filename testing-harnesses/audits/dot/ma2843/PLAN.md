# MA2843: avoid repeatedly clearing a wide exact digest map on narrow packs

Pack readers reuse a two-pass repeat detector. A large exact digest map
left behind by a wide pack can be cleared after every much smaller
check. Compare right-sizing only when its previous occupancy is far
above current demand, and an eight-key inline exact tier for up to
four repeat-slot hits. The first repeated entry and complete digest
proof stay the same; no probabilistic acceptance, format, or CRC change.

Use a verified native 210,434-row pack and ordered narrow windows from
it. Compare fresh small, wide-then-small, wide-then-mid and wide-only
controls. Explicit ordinary duplicates must report the same exact row.
Measure the repeat detector separately before considering propagation
to real pack-open workloads. No default selected.

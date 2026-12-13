# MA2778: compare seal rows without a second roster allocation

The verifier still rereads the trailer and seal and checks every
frame, CRC, index row and offset. A shared parser compares its
decoded rows directly with the first scan's roster rather than
allocating a second list. All 64 native replays matched exact
reports and group bytes. Twelve existing seals agreed on the
equal, shortened and modified in-memory roster comparisons.

| 56,832-frame valid history | Stock | Extent only | Comparison only | Both |
|---|---:|---:|---:|---:|
| Shallow verify allocation | ~95.6 MB | 81.5 MB | 81.3 MB | 67.3 MB |
| Deep verify allocation | ~81.6 MB | 67.5 MB | 67.3 MB | 53.3 MB |

Comparison alone saved ~15–18%, with mixed timing. Both saved
~30–35% of whole-history allocation, every pair. The lighter
libarchive full verification saved only ~1% with both, without
the sustained light-control slowdown seen in the decoder trial.
Retain this prototype and repeat with independently built exact
owner/extent/clean comparison before recommending either patch.

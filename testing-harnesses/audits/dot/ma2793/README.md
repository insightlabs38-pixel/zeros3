# MA2793: natural archive histories break planted extent locality

Independent control for LR818's prepared contiguous fixtures.
MA2755's stock chunking, reclamation and authority migration had
already stored 72 unmodified members from each of three libarchive
releases in a native 401-record pack. On the frozen owner engine,
shared body cache, window reads and prefetch were off for observation.
All 432 signed whole and 4 KiB range responses matched source bytes.
Every observed single-record callback matched a validated pack index
row and real offset. Physical pack/authority inputs unchanged.

| Exact signed lane | Single-record callbacks | Zero-gap extents, original order | Exact observed record bytes |
|---|---:|---:|---:|
| 216 ranges | 288 | 288 | 1,058,862 |
| 216 whole | 219 | 213 | 2,860,530 |

Three other pack runs per lane are outside the callback accounting.
Even unrealistically sorting all range callbacks by physical position
before reading saves only eight zero-gap extents. Widening gaps to
4 KiB reaches 269, but moving a dependent base lookup ahead of its
program is not implementable merely by sorting the observations.
Projected 128 KiB windows would read 32.1 MB for range callbacks
versus 5.39 MB at 16 KiB; those are size/reuse projections, not native
disk traffic or performance. Preserve existing defaults and test
window size separately. No format or deployed change.

# MA1867: Smaller local header windows trade fewer copied bytes for calls

Native DF79 full deep Verify after private raw+DEFLATE read scratch.
Four header batching arms, three rotated sets on each layout. Only the
local path changes; offloaded forward streaming remains at its prior
settings. Each complete report and all 144 signed ranges matched.

| Lane | Returned by header pass, stock→64 KiB window/32 KiB gap | Calls |
|---|---:|---:|
| Raw 4 KiB | 7.98→7.86 MB | 40→120 |
| Raw 64 KiB | 33.55 MB→8,192 B | 128→512 |
| DEFLATE 64 KiB | 5.02→4.65 MB | 31→79 |
| Raw 256 KiB | 1,536→1,536 B | 96→96 |

At 64 KiB raw the selected arm used 0.66 MB instead of 4.85 MB allocated
and process CPU median 65.1 instead of 71.7 ms. The 4 KiB raw arm used
2.32 instead of 6.25 MB despite nearly the same returned bytes. A tighter
16 KiB gap reduced compressed header-copy bytes more but added calls;
use the 32 KiB gap as the more conservative local candidate.

These are bytes returned to the header-check pass, not physical disk I/O.
The other Verify stages still read and hash data. The clean patch
combines this local window with the already validated order from MA1866.

Reproduce via the adjacent test/generator/launcher on pinned DF79,
MA1826/MA1857/MA1858 source support, and LR596 corpus.

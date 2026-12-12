# MA2266: DF82/DF83 exact sparse-data gate
Read-only integrated DF82/DF83 pin `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`,
engine blob `649a7525f33c60466fbab33a24e5dac106814c97`, the same six verified
MA2262 SQLite inputs. On each buffer of at least 16 KiB, at most eight
evenly spaced 256+15-byte comparisons can opt it into exact zero-tile
scanning. Require two positive samples; a miss chooses ordinary window
processing. Every skipped tile must still pass the full byte equality
check. No probabilistic acceptance of content, changed IDs, or format.

Eight complete four-arm rotations on each fixture family. All 64 full
catalog/run builds, verification bytes, and restores were exact. Adaptive
selected all 33 source buffers and elided 27,663,420 windows in each
zero-heavy apply; it selected zero of 33 buffers in the populated controls.

| Lane | Identical stock B/A CPU | Adaptive vs stock A / B CPU | Adaptive compared with forced 256 CPU |
|--|--:|--:|--:|
| Zero-heavy SQLite | 1.020× | 0.441× / 0.445× | 0.995× |
| Populated SQLite | 0.998× | 0.978× / 0.965× | 0.996× |

Sparse remaining elapsed (after source read and content hashing) was
0.168× / 0.171×, better in all eight pairs. Whole sparse CPU improved
in seven of eight pairs against each stock label. Dense differences near
flat should not be sold as a general CPU gain. A separate mixed-content
and page-size holdout is needed before selecting a reusable patch.

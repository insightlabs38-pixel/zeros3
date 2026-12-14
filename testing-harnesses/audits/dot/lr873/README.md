# LR873 · Packing real optimizer cache frames halves ext4 file blocks

Stock optimizer runs produced 169 real compressed cache frames on
curl, CMake and libarchive release inputs. Sync each file before
reading its actual allocated blocks. Group either the 49 tiny D/E
frames or all entries in a disposable fixed-index container, retaining
every original frame byte and its independent stock key/CRC check.
No new production cache format, directory-block or inode bytes counted.

| Layout | Allocated file bytes | Reduction |
|---|---:|---:|
| 169 stock files | 1,028,096 | Reference |
| Group only 49 tiny frames | 835,584 | 18.7% |
| Group all 169 frames | 532,480 | 48.2% |

The tiny members fell individually from 200,704 to 8,192 allocated
bytes. Both containers checked every index extent and reopened frame;
all 218 checks (49 + 169) preserved framed bytes and decoded SHA.
The all-entry layout includes 6,945 bytes of compact index overhead.
There are no extra compression gains in either layout.

This is a physical read-only layout result, not a production write
or latency result. [LR874](../lr874/PLAN.md) charges replacement after
actual edits; [LR875](../lr875/PLAN.md) measures warm point reads.
See [source comparison](SOURCES.md) for the grouping tradeoffs.

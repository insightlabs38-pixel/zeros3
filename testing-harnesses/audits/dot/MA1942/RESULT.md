# MA1942: Small catalog read coalescing depends on ordinal locality

Replay ordered candidate lists from MA1940's three native sketch
families against a 400,000-row local file; target-private dedup and
an eligibility cap preserve used order. The test verifies row IDs,
used-row counts and a digest folded from size and a digest prefix.
I/O counters are ReaderAt calls and bytes returned from the file,
not disk traffic. Four rotated repeats per condition.

| Candidate trace | Single reads | Bounded descending-streak reads | Returned bytes baseline / streak |
|---|---:|---:|---:|
| Compiler SSA | 3,098 | 2,785 | 136,312 / 151,492 |
| net/http | 5,391 | 5,126 | 237,204 / 254,980 |
| archive/compress/encoding | 5,330 | 4,949 | 234,520 / 256,344 |
| Dense descending control | 7,680 | 320 | 337,920 / 337,920 |
| Scattered control | 7,680 | 7,680 | 337,920 / 337,920 |

Unconditional 16-row read-ahead increased bytes 13–14x on derived
traces. Tight streaks avoided most of that cost, but on derived
traces the call reduction is only 5–10% and ratios in this brief
local phase are not enough to justify an optimizer change.

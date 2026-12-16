# MA4122: smaller native records beat smaller decoded windows on this raw fixture

Kept 256 KiB logical plane width in every arm; the log label
record-262144 is stock CDC, **not** a fixed-record 256 KiB control.
Verified descriptor refs before testing. Across three distinct real
BF16 families, all 360 signed replies per ordinary/race lane matched.
Source byte, request size, read-count and ext4 rows matched in both lanes.

| Family | Stock scattered codec B | Fixed 16 KiB | Stock dense codec B | Fixed 16 KiB |
|---|---:|---:|---:|---:|
| Qwen | 4,367,004 | 885,600 | 1,211,067 | 885,600 |
| Smol | 3,195,769 | 885,600 | 1,122,648 | 885,600 |
| OLMo Instruct | 3,670,506 | 885,600 | 1,029,623 | 885,600 |

Fixed 16 KiB reduces scattered source bytes 72–80% and dense bytes
14–27%, for +8,192 B ext4 in each store (1,593,344 → 1,601,536 B).
It reads 54 source records in each scatter batch vs 49–50 stock, so
do not infer latency or physical-device bytes. 64 KiB holds the
same ext4 blocks but scarcely reduces Smol scatter and increases
its edge source bytes. Many payloads are essentially raw in this
qualification. [MA4150](../ma4150/PLAN.md) isolates explicit
compression, larger F32 and BF16 tensors, and wide ranges. Require
history sharing and natural signed serving controls before promotion.

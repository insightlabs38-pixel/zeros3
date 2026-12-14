# LR813 — Native authority seal gap and kind bitmaps save 2.6% in ext4 shadow files

Both default-size DF91 seal groups were encoded as actual synced
ext4 shadows, keeping all original group body bytes, and charging
unchanged active group allocation. Each decoded model reconstructed
the original canonical seal payload exactly. No live group format
was changed.

| Layout | Charged ext4 allocation |
|---|---:|
| Current group set | 3,117,056 B |
| Forward gap | 3,076,096 B |
| Gap and record-kind bitmap | 3,059,712 B |
| Packed zero-gap plus kind | 3,035,136 B |

Best reduction is 81,920 B (2.63%) for this tiny-record group cohort.
The last encoding used 0.865× median CPU in an isolated warmed table
decode, but only five of seven pairs improved, and it excludes full
reload and compatibility costs. Hold a new serialized group format.

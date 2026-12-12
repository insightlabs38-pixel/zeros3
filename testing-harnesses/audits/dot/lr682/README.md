# LR682: do ordinary-sized seals benefit from reframing?

Build four native J1 seals at the normal 1 MiB logical floor
using varied nginx release bytes and constructed long keys.
On an offline clone, reframe the same exact journal with the
stock 256 KiB block target and verify the whole stream, native
deep replay, surviving object, and each old cursor through fresh
shared opens. Timing is over warm local fixtures.

| Metric | Stock | Reframed |
|---|---:|---:|
| Segment files | 4 | 1 |
| Serialized history + descriptor | 2,670,071 B | 2,669,135 B |
| Real allocated history + descriptor | 2,674,688 B | 2,674,688 B |

Older-cursor paired median wall ratios were 1.116, 1.458 and
1.415 across three anchors, with only one win out of 21 pairs.
The tiny-seal gain did not transfer to the normal-floor case:
no physical gain and worse cursor costs. Do not routinely
reframe ordinary seals. This uses the existing format and was
tested only on a separate disposable clone.

# MA5028 ordinary: clustered cohort really releases under byte cap

Two genuine provider objects, 232,035 bytes each, were built from
contiguous pack ordinals. A 57,900-byte source budget can select one
member but cannot complete an object. At the full cohort's 231,600-byte
source budget, stock selected all four of one original.

| Byte-capped epoch | Retired members | Reported writer bytes | Old objects actually removed that epoch | Provider-client GETs / bytes |
|---|---:|---:|---:|---:|
| 1 | 4 | 33,120 | 1 | 5 / 98,703 |
| 2 | 4 | 33,120 | 1 | 5 / 98,703 |

Both originals are physically absent from the signed loopback roster;
all eight signed survivor bodies matched after reopen. No ranking or
collector change. Focused race pending. Comparing with MA5018 changes
both grouping and budget mode, so do not attribute the contrast
solely to spatial layout or integer source count. [MA5034](../ma5034/PLAN.md)
will exercise only the two missing cross cells with stock semantics.

# MA4634: signed batches with bounded indexed manifest reads

The same 384 manifests go through the full signed replay. 124 come
from actual published native packs: no loose fallback exists for
those rows. Direct over-budget admissions for each packed record
refuse before returning bytes. The oversized legitimate loose rows
and absent rows retain the existing signed point fallback.

| Lab arm | Total requests | Point fallback | Batch source bytes |
|---|---:|---:|---:|
| Original bounded reply, unbounded source | 19 | 7 | 36,420,267 |
| Bounded loose-only source | 143 | 131 | 1,238,822 |
| Bounded loose and indexed source | 19 | 7 | 1,859,687 |

Every row and proof outcome was exact in ordinary and race. The
counter excludes point fallback bytes and does not measure device
traffic. The indexed arm reuses one locator snapshot, checks stored
and decoded sizes before read and still verifies the digest. Test-only;
no production route, scheduling or admission default change.

# LR556 | Eighteen-cycle holdout: bounded tiny-pack consolidation never fires

Extend LR555 to 18 native release/reversion cycles and six catalog updates, keeping one prior version. Compare stock period-mixed, epoch+family separation, and separation with the existing 256 KiB / three-pack consolidation threshold. All 3,348 signed live parts and final packs after each cycle match exact reference bytes.

| Layout | Cumulative replacement writes | Peak live pack count | End allocated pack bytes / pack count |
|---|---:|---:|---:|
| Period mixed | 20,881,865 | 6 | 11,870,208 / 4 |
| Epoch and family | 159,812 | 8 | 11,894,784 / 7 |
| Epoch and family + 256 KiB consolidation | 159,812 | 8 | 11,894,784 / 7 |

The existing tiny-pack gate selected no packs. The extra live packs are not just numerous sub-256 KiB fragments in this corpus. Placement reduced cumulative replacement writes over all cycles rather than only one expiry, with a 24 KiB final allocation difference; this is a retained fixture, not a steady production WAF forecast. LR557 checks descriptor pressure and LR558 tests thresholds that can reach the actual sizes.

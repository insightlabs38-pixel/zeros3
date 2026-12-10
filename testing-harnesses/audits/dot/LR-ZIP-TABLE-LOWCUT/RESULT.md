# LR-ZIP-TABLE-LOWCUT: real table cuts only help one retained family

Lower thresholds actually split descriptors. All 27 shadow replays still match original ZIP bytes, and threshold-zero table members/root IDs match the native producer. The record price includes both exact envelopes and unchanged canonical body; table rows are unique modeled metadata records, not actual ReadAt counts.

| Family | Cut threshold | Newest price change | Three-release price change | Metadata records, three releases |
|---|---:|---:|---:|---:|
| curl | 1 KiB | +0.60% | +0.58% | 11 → 61 |
| curl | 2 KiB | +0.16% | +0.19% | 11 → 28 |
| nginx | 1 KiB | +1.14% | -3.75% | 22 → 143 |
| nginx | 2 KiB | +0.12% | -1.92% | 22 → 50 |
| jq | 1 KiB | +1.09% | +0.96% | 10 → 55 |
| jq | 2 KiB | +0.56% | +0.51% | 10 → 32 |

The strongest retained estimate is 3.75% lower for nginx at 1 KiB, but the metadata record count grows from 22 to 143; geometry and newest-only price both worsen. curl and jq do not win. Keep the same-format prototype but do not choose a default or claim allocated disk reduction. Reconsider only on a larger independent archive history with a read cost that prices the extra members.

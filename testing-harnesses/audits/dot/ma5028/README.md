# MA5028: byte budget released one clustered original per epoch

**Verdict:** actual release on the controlled clustered layout, not
a recommendation for a new scheduler or default offload order.

Pristine DF123/124; two distinct 232,035-byte objects from contiguous
source ordinals, four cold packs in each. A 57,900-byte budget nominated
one member with no complete original. At 231,600 source bytes, stock
fit a full group without a change to local staging or auth rules.

| Epoch | Retired | Reported carry writer bytes | Old provider objects removed in epoch | Client GETs / bytes |
|---|---:|---:|---:|---:|
| 1 | 4 | 33,120 | 1 | 5 / 98,703 |
| 2 | 4 | 33,120 | 1 | 5 / 98,703 |

Actual collector receipts and signed provider listings confirm the
two removals. All eight signed bodies exact after reopening in both
focused ordinary and race; all printed measured fields match. The
replacement data was still local at this checkpoint. Zero originals
in this test is not a claim of zero steady-state provider footprint.

Comparing to [MA5018](../ma5018/README.md) changes both geometry and
budget mode. [MA5034](../ma5034/PLAN.md) tests the two missing cells
and verifies the final footprint after replacement packs are shipped
and reread. Registered backups still decide release independently.
No production ranking or collector change.

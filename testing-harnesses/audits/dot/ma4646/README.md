# MA4646: native ext4 alignment and mixed-width reversal

Two 1,024-manifest scratch corpora; the native persisted raw pack index
and every payload SHA matched in ordinary and race. The mount and
4 KiB blocks are verified in the actual fixture.

| Layout | Tiny allocated and files | Mixed allocated and files |
|---|---:|---:|
| 10 rows per pack | 421,888 B / 103 | 1,679,360 B / 103 |
| 11 rows per pack | 765,952 B / 94 | 1,605,632 B / 94 |
| 64 rows per pack | 393,216 B / 16 | 1,363,968 B / 16 |
| One pack | 389,120 B / 1 | 1,306,624 B / 1 |

Tiny width 10 fits one block per pack; width 11 steps over it. The
direction reverses with mixed record sizes. Group width alone is not
a byte-admission rule. A conservative 4 KiB planner using the *v1*
record header underfilled the *v2* tiny corpus (114 instead of 103
files), and forced 205 larger mixed singleton packs. These are valid
conservative-policy results, not actual v2 ceilings. [MA4660](../ma4660/PLAN.md)
uses the established format-aware accessor and verifies planned
logical lengths against both native formats. No live repair policy applies.

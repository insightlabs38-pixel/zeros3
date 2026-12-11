# MA1660 | Compact owner collection still has a mixed-width cost

Pin: `6f3505b4ce112793e6ea6245bd2485b0f8933416`. All arms include the startup improvements qualified in MA1658. Compare the existing separate read, MA1659 record staging, and direct unit staging with a compact ordered offset array. Exact unit proofs match, and all 60 signed byte checks passed in owner-open runs.

| Fixture | Median CPU ms, separate / MA1659 / compact | Allocated B, separate / MA1659 / compact |
|---|---:|---:|
| Dense, 6,144 units | 13.45 / 9.93 / 10.05 | 9,781,536 / 9,303,564 / 9,475,216 |
| Mixed width, 280 units | 5.44 / 5.68 / 5.42 | 3,012,736 / 3,274,112 / 3,256,404 |

The dense CPU gain repeated but the first experiment's dense allocation direction did not: MA1659 measured higher allocations for staging, this replay lower. Compact staging was not consistently better than ordinary staging and still used about 8% more allocation on mixed width than separate reads. No seam is currently justified for the production patch. Keep both experiments reproducible and test the distinct contiguous journal compare, not another fine-tuning round of candidate structs.

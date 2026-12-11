# MA1704 | Tiered first history block still has a small-store cliff

Add a 32-row private head and 128-row initial slab before 512-row blocks, comparing against legacy history and the qualified but unconditional stage. 105 exact full dry and signed read receipts on separate native small and dense configurations.

| Current / history roots | Legacy allocated B | Unconditional block | Tiered initial block |
|---|---:|---:|---:|
| 128 / 4 | 235,776 | 276,472 | 235,752 |
| 128 / 33 | 274,648 | 314,696 | 274,000 |
| 256 / 129 | 622,168 | 659,408 | 675,792 |
| 1,024 / 700 | 2,905,568 | 2,717,576 | 2,733,936 |

The small-head idea fixes one cliff but adds another and still spends additional allocation at 129 rows. Don't tune another first-block tier. MA1705 tests choosing the incumbent on a conservative lower bound of fewer than 512 persisted historical keys, while retaining block staging on its proven heavy lane. No strategy selected here.

# MA2183: Fixed history for repeated missing-CDC prices

Compare full map history against direct-mapped 1/4/16/32-slot fixed histories, all after the regular CAS presence check. A reuse hit requires both identical typed digest/length and equality of the bytes to price. On collision or miss, recompute the old price. No persistent cache or new format. All price vectors match the stock loop.

The 16-slot lane balances the first test set:

| Native pricing fixture | Compressions stock → 16 | Allocation | CPU | Wall |
| --- | ---: | ---: | ---: | ---: |
| Burst repetition | 72 → 36 | 0.994× | 0.480× | 0.480× |
| Separated repetition | 126 → 108 | 1.000× | 0.901× | 0.902× |
| Unique compressed input | 270 → 270 | 1.000× | 0.971× | 0.996× |

Seven paired native runs. The map finds all 36 separated hits versus 18 for the fixed table, but allocates more. Four slots find only nine; 32 do not increase hits on this fixture. One previous-entry slot misses both repeated shapes. Six modes across three fixtures give 126 exact comparisons. This is the feature pricing loop, not the full optimizer. Use the MA2182 generator first, then this source and test. Next check the best bounded variant on complete cold plans with MA2179 already in place.

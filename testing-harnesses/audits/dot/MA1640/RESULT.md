# MA1640: fused page and payload validation held

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
Reuse the key and payload from the already CRC-checked page
structure walk, instead of rebuilding each key a second time.
Keep both sets of checks, structural error priority, and exact
bucket counts. Test fusion alone and with grouped bucket counts.

| Checkpoint shape | Stock CPU | Fused CPU | Fused + grouped CPU |
|---|---:|---:|---:|
| 1 bucket, 8,192 objects | 28.01 ms | 28.35 ms | 27.59 ms |
| 128 buckets, 4,096 objects | 12.37 ms | 12.95 ms | 12.37 ms |
| 8 buckets, 2,048 objects plus history | 13.83 ms | 14.42 ms | 13.13 ms |

Seven interleaved rounds per arm. 189 signed GETs and list/count
checks after checkpoint adoption agreed. Fusion alone showed no
CPU benefit; combined wall time was within about 1.3% of stock
in all three cases. Grouping retained the allocation-count effect
from [MA1638](../MA1638/RESULT.md), without a broad byte or latency
improvement. Neither change is selected. Lower allocation counts
are not proof of lower retained memory.

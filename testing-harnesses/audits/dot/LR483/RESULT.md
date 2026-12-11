# LR483: byte-budgeted manifest/body tiles

Extend LR482's native-offset model: each tile groups as many adjacent manifests and same-pack bodies as fit up to the next file-offset boundary, with no padding. Its payload sizes are the actual encoded lengths learned from verified inputs, not estimated compression sizes. If one pair cannot fit the remainder, it can cross the boundary. Neither codec nor pack membership is changed in the model.

| Tile boundary | 1,000-key LIST modeled calls, plain / rich | Point file-page coverage, plain / rich (2,400 GETs) |
|---|---:|---:|
| Stock pack order | 1,000 / 1,000 | 2,881 / 2,879 |
| 4 KiB | 401 / 405 | 2,882 / 2,884 |
| 8 KiB | 204 / 206 | 3,966 / 3,977 |
| 16 KiB | 102 / 106 | 4,777 / 4,788 |
| 32 KiB | 56 / 60 | 5,167 / 5,179 |

4 KiB adds only one and five modeled point pages out of about 2,880 while cutting LIST call count about 60%; LIST bytes are the exact necessary records in these modeled tiles. The fixed-count actual writer is tested separately. To test byte-aware placement with these same budgets in an actual writer, obtain final encoded lengths without unbounded staging or weakening per-record verification. These are not cold I/O or signed performance measurements.

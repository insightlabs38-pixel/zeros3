# MA1694 | Decode directly into a private current-root row

Stock vs. direct current root enumeration vs. direct plus one stack-owned row target for base-table decoding. Overlay entries and observer/online paths retain their usual behavior. The same parser performs all original row validation and errors; only the temporary object pointer is avoided when the caller immediately projects it into a reach step. All 42 full dry reports and 84 signed survivors match.

| Fixture | Allocated B, stock / direct / direct + private row | Allocation counts, stock → complete |
|---|---:|---:|
| 6,144 current roots | 10,765,456 / 9,741,776 / 9,144,216 | 61,734 → 55,572 |
| 1,024 current and 2,048 historical | 6,593,776 / 6,504,280 / 6,405,712 | 35,073 → 34,038 |

The private row removes about one object allocation per current base row without altering verified values; total bytes fell about 15% dense and 3% retained against stock. Warm dense CPU improved 18.91 → 16.11 ms; historical CPU was flat/noisy. Keep history streaming out of any clean patch unless its separate timing is resolved.

# MA375: Separate compact sorting scratch from exact UUID inventory

The existing map planner sorts full 48-byte output entries after hashing every unique UUID. Test direct grouped scans for monotone UUIDs and exact 32-bit ordinal sorting for unsorted arrays. Neither drops rows or abbreviates SHA-256. A sorted group checks all declared SHA strings before emitting a single canonical output row. The monotone-only variant keeps the stock map for distributions where a real sort would be needed.

| 262,144-row shape | Stock ms / MB | Compact ordinal ms / MB | Monotone-only ms / MB |
|---|---:|---:|---:|
| Ascending unique | 233.0 / 33.58 | 18.5 / 12.58 | 17.2 / 12.58 |
| Nearly ascending unique | 223.8 / 33.58 | 30.1 / 13.63 | 229.0 / 33.58 |
| Random unique | 222.3 / 33.58 | 128.9 / 13.63 | 234.8 / 33.58 |
| Reverse unique | 208.6 / 33.58 | 23.1 / 13.63 | 191.9 / 33.58 |
| 4,096 reused, shuffled | 37.8 / 21.19 | 114.4 / 1.25 | 38.0 / 21.19 |
| Single aliased UUID | 9.2 / 20.99 | 7.0 / ~0 | 7.3 / ~0 |

Three interleaved medians per mode in an isolated Go harness with the exact stock extraction. Absolute times are host-sensitive. A blanket sorted replacement is rejected because unsorted heavily reused manifests take much longer. Safe next step: prove the monotone path using real entry structs and actual bundle imports; verify how often snapshot key order correlates with UUID order before expanding. Also test descending as a cheap exact branch, and confirm that the late-failure case still retains the stock conflict diagnostic. No engine patch applied.

Run go test -v stock_test.go ordinal_test.go. MA374's extract.py contains the same source extraction, and SHA256SUMS covers both harness and results.

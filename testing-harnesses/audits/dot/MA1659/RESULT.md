# MA1659 | Owner-only single-pass authenticated-unit experiment

Against the startup workspace/filter/block changes on `6f3505b4ce112793e6ea6245bd2485b0f8933416`, collect unit payloads during the existing raw-record scan instead of making independent reads for the same bytes. Record hash/header and per-unit HMAC verification are still required. Candidates after the final valid prefix are discarded; scratch bytes are copied before reuse. Memo cache hits and live shared opens use the existing path.

| Fixture | Median CPU (ms), separate → fused | Median allocated bytes, separate → fused |
|---|---:|---:|
| 6,144 confirmed units, dense | 13.91 → 12.05 | 9,527,192 → 9,819,656 |
| 280 confirmed units, mixed width | 5.60 → 5.54 | 2,754,488 → 3,018,980 |

The isolated experimental collector returned identical unit lists and all 40 owner reopens returned exact independently signed bytes. Wall time on dense fell 12.85 → 11.02 ms; the mixed case barely moved (5.37 → 5.28 ms). Extra temporary staging outweighed the allocation reduction from copying only frames and tail. Warm single-machine screen only; no recommendation to qualify this implementation as-is. MA1660 tests a smaller staging layout.

# LR1184: exact descriptor sizing arithmetic

8,193 chunk references, explicit length plus exact emitted JSON.
All methods agreed around decimal boundaries and 120,000 positive
int64 draws; held emitted bytes equal and used a reused output buffer.
Five native rounds per method, duplicate append controls. Scalar tests
below are not a signed end-to-end benchmark.

| Length profile | Append controls µs | Decimal ladder µs | Log2 count µs |
|---|---:|---:|---:|
| cdc | 547.33 | 461.87 | 431.70 |
| wide | 761.36 | 527.82 | 522.22 |
| zeros | 415.73 | 446.49 | 396.03 |

The sizing-only replacement improved the CDC-shaped complete render
from 547 to 432 microseconds. The zero-heavy case barely moved and
the wider case had an outlying repeat. This justifies a signed,
same-writer comparison before adding new arithmetic to production.

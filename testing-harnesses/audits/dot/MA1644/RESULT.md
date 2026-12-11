# MA1644: reduce allocation during confirmed publication replay

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
Use 4,096 actual durable J1 transaction units. Compare stock,
owner journal-compare scratch, same-key verifier reuse inside
a segment read, and both. Shared opens already reuse their
journal-compare buffer. SHA-256 HMAC, constant-time comparison
and object and journal proofs are unchanged.

| Opens | Stock bytes / allocations | Best relevant trial | CPU median |
|---|---:|---:|---:|
| Owner | 10,858,032 / 33,881 | 8,889,956 / 9,314 (both) | 18.43 -> 12.43 ms |
| Shared | 10,843,544 / 29,710 | 8,881,184 / 9,238 (verifier) | 14.94 -> 12.45 ms |

Six rotated rounds per arm; all 48 signed reopened GETs exact.
Each authenticated unit's offsets, sequences, tail and journal
frames matched. Scratch alone mainly helped owner allocation
count. CPU timing varied, including isolated high outliers,
so the reported medians are fixture results, not broad latency
guarantees. Qualify the clean private workspace separately.

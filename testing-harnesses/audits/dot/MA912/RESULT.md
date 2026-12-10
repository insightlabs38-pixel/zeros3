# MA912: lazy CAR index bytes are not charged when first materialized
Qualified MA907 source, 432 exact native signed ranges, 24 independent archives and three parsed-cache budgets. Compare fresh caches warmed by body-only or index-only work on the same bytes. This is a lower bound from retained Go slice capacities plus fixed row objects, not RSS, not an estimate for other cached formats and not a production-default budget crossing.

| Configured cache | Same surviving CAR IDs | Reported total, either lane | Base owned by CAR alone | Added retained index bytes, uncharged |
|----:|----:|----:|----:|----:|
| 2 MiB test limit | 17 | 1,978,698 | 1,946,424 | 860,160 |
| 4 MiB test limit | 24 | 2,823,332 | 2,775,856 | 1,228,800 |
| 96 MiB default | 24 | 2,823,332 | 2,775,856 | 1,228,800 |

At the 2 MiB limit, native CAR values alone retain at least 2,806,584 bytes after index warm-up, 33.8% over the nominal entire limit, before other typed entries. Per-ID base charges also estimated 1,755,610 bytes below 1,946,424 bytes of owned capacity. The eligible first-tail-only memo is immutable but it changes cache cost, and lazy body-only paths avoid it. Static worst-case charging before any suffix request could penalize the main body benefit; test actual materialization charging and corrected parsed-base charges separately, including eviction impacts and concurrent first index requests.

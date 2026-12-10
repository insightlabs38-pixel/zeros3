# MA991: keep SQLite fanout 64 despite a repeatable warm metadata signal

Two new real 4 KiB-page SQLite files compared current 64-A, an identical 64-B store, and 32; 4,320 exact signed ranges plus six exact whole controls. Packed stores were native, a warm root was explicitly primed, and shared verified chunks were cleared in each timed request. Allocated filesystem storage matched exactly in one fixture and grew 8 KiB in the other. The serialized representation rosters grew from 374 to 724 bytes and from 1,109 to 2,194 bytes. Registry counts are independent from local device traffic.

| Fixture | Fresh root | Lane | Pack p95 A/A | Pack p95 32 | Wall p95 A/A | Wall p95 32 | Alloc A/A | Alloc 32 |
|---|---|---|---:|---:|---:|---:|---:|---:|
| current | false | cross-4k | 1.000 | 0.826 | 0.692 | 0.599 | 0.936 | 0.919 |
| current | false | sparse-4k | 1.000 | 0.896 | 1.109 | 0.885 | 0.963 | 0.932 |
| current | false | wide-64k | 1.000 | 0.984 | 0.834 | 0.863 | 0.968 | 1.042 |
| current | true | cross-4k | 1.000 | 0.859 | 0.856 | 1.113 | 0.996 | 1.006 |
| current | true | sparse-4k | 1.000 | 0.932 | 1.060 | 1.235 | 1.085 | 1.048 |
| current | true | wide-64k | 1.000 | 0.989 | 0.886 | 1.459 | 1.017 | 0.986 |
| overflow | false | cross-4k | 1.000 | 0.830 | 1.069 | 0.748 | 1.000 | 0.989 |
| overflow | false | sparse-4k | 1.000 | 0.897 | 0.908 | 0.934 | 0.988 | 1.011 |
| overflow | false | wide-64k | 1.000 | 0.990 | 1.095 | 0.931 | 1.000 | 1.022 |
| overflow | true | cross-4k | 1.000 | 0.923 | 0.893 | 0.837 | 1.030 | 1.032 |
| overflow | true | sparse-4k | 1.000 | 1.002 | 0.942 | 1.042 | 1.000 | 1.033 |
| overflow | true | wide-64k | 1.000 | 1.006 | 0.846 | 1.175 | 1.000 | 1.018 |

Warm 4 KiB range bytes fall around 10–17% in both held-outs; pack-call counts do not fall. Fresh short timing is mixed and fresh wide p95 is 17–46% worse against baseline A, with baseline B actually improving. No storage win. Retain 64 rather than spending freshness and wide-read headroom for the warm niche; use the existing prototype for future workloads whose root is known to stay warm.

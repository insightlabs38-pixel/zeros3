# LR444: sparse disk residency beats whole recall on short phased reads

**Decision: keep the existing sparse remote-page mirror behavior.** Actual
current DF69/70, official curl/nginx archive bytes, two caps, fixed and
alternating hot archive, five phases and an engine/remote-cache reopen
between phases. Real object read/upload/verification used loopback S3.
960 signed ranges were byte-exact and every final deep store check passed.
Initial common offload is excluded; disk figures are allocated file blocks
of the retained sparse cache or fully recalled packs.

| 4 MiB case | Sparse cache remote bytes | Whole-policy remote bytes | Peak local incremental sparse / whole |
|---|---:|---:|---:|
| Stable nginx | 524,288 in | 1,280,447 in; no writes out | 544,768 / 1,282,048 B |
| Alternating nginx and curl | 851,968 in | 7,209,739 in + 2,563,238 out | 921,600 / 1,282,048 B |

Alternating whole-policy demand reads alone **look** cheaper (655,360 in),
but placement fetched 6,554,379 bytes including verification, almost
all of the difference. Curl's actual 4,254,628 B pack did not fit 4 MiB;
nginx's 1,281,619 B pack did and was recalled three times. At 1 MiB neither
pack fit: sparse retained 544,768–921,600 physical bytes and cut remote
reads from 2.62 MB to 0.52 MB stable and 2.23 MB to 0.85 MB alternating
relative to whole-only's RAM fallback. Both obeyed these test caps.

This tests the phase-cost lesson from [MOST](https://www.usenix.org/conference/fast26/presentation/tu)
without importing its device-load-balancing conclusions. It does not
compare long sequential scans, WAN tail latency, actual SSD WAF, or
all occupancy near hard caps. Do not build a duplicate sparse cache
or make whole recall automatic from these trace results.

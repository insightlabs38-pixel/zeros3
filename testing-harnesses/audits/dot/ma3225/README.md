# MA3225: Grouped expiry under signed foreground writes

32 normal and 8 race traces on a J2 split owner each published and
read back 60 exact signed objects while retiring 128 properly
journaled older uploads. Compare stock, widths 4 and 16, plus an
identical stock arm. One controlled profile added 1.2 ms before
each journal sync. It simulates slow barriers, not remote media.

Median of normal per-trace measurements, delayed profile:
| Width | Expiry finish | Client PUT p95 | Scheduled PUT p95 |
| --- | ---: | ---: | ---: |
| 1 | 379 ms | 6.82 ms | 230 ms |
| 4 | 98 ms | 6.39 ms | 89 ms |
| 16 | 26 ms | 5.86 ms | 47 ms |
| Duplicate 1 | 378 ms | 6.79 ms | 229 ms |

Width 16 beat both stock arms in all four delayed pairs for these
metrics. Without injected delay, expiry finished around 1.65–2.00
ms, client PUT variation overlapped duplicate stock, and scheduled
p95 was around 1.28–1.36 ms. No broad native speed claim.

A cancellation delivered during the first sync left exactly the
in-flight group's 1, 4 or 16 aborts committed. It stopped before the
next group in normal and race. This bounds one real tradeoff.
Do not promote until MA3226's acknowledgment and MA3229's pre-ack
cut cases finish. MA3231 is the independent J2-only proposal.

# MA3267: Skip part-less session copies in standalone reachability

Trial only. Filter uploads with no part roots before copying the
standalone reachability snapshot, under the same store lock.
Keep the epoch-based mark input and ordinary full upload
inventory unchanged. Part-less uploads still count in Stats and
remain visible in LIST; the test adds a first part after an
earlier scan and checks the newly live root.

| 65,536 added sessions | Allocated bytes, stock → filtered |
| --- | ---: |
| All added sessions empty | 64,590,340 → 72,667 |
| Every seventh session populated | 66,691,712 → 9,844,365 |
| All added sessions populated | 79,274,512 → 81,516,000 |

Two preexisting real-seeded sessions remain in each fixture.
Medians of three method samples per arm with duplicate stock.
The dense control used about 2.8% more allocated bytes; this is
not a root-lock or foreground writer p95 result.

Normal and race matched current and multipart tables, complete Stats and LIST for 66
genuine sessions, and shared expiry/reopen were checked. The
lifecycle control exercises unchanged epoch-based maintenance;
it does not establish an epoch-capture allocation saving. No
format or default change. Do not add these percentages to the
compact run patch: [MA3273](../ma3273/PLAN.md) prices the overlap.

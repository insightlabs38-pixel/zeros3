# Accepted independent patch #508: fragmented consumer carry
Exact DF231 owner normal/race/producer/replay all exit 0. Final engine blob d62db02e6bd932d71a2d9c1c0ba4f503fcc9b26d, SHA256 6fd487275bc285d831f54cd4d58f728b15144bf7c5e0949512d93899ec0abc6d.

Partial owned carry appends only the new bytes, rather than joining and then cloning the growing record. Once a line completes, exact pending bytes, stop and callback transitions remain unchanged. Differential stock state including empty writes, partial line, bounded stop and callback failure. Actual signed Django stream plus 285,537-byte source-derived JSON record, complete native consumer and replay, deep store proof.

| Record / fragment bytes | Normal median allocation before → after | Race median before → after |
|---|---:|---:|
| 4,512 / 31 | 3,307,968 → 182,464 | 3,308,032 → 182,528 |
| 4,512 / 4,096 | 115,136 → 108,992 | 115,200 → 109,056 |
| 4,512 / 65,536 | 39,360 → 39,360 | 39,424 → 39,424 |
| 285,537 / 4,096 | 133,320,192 → 14,340,544 | 133,320,192 → 14,340,608 |
| 285,537 / 65,536 | 15,729,104 → 10,486,224 | 15,729,152 → 10,486,272 |

Panels eight records per arm, host timing variable; these are allocation costs, not peak memory or throughput claims. No format, new limit, security or replay semantics change.

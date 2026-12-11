# MA1275: standard pipe matches the bounded upload handoff

Pinned DF69/70 engine unchanged (Git blob
`a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`), Go 1.27 linux/amd64.
Test-only stock buffering, MA1262's handoff and a standard `io.Pipe`
with one fixed 64 KiB producer slab and explicit context-to-Close bridge.
Separate-process signed loopback origin; five interleaved triples at each
of three sealed pack sizes. All 45 authenticated object readbacks exact.

| Pack bytes | Stock / handoff / pipe median client allocated bytes | Median client wall, ms |
|---:|---:|---:|
| 918,060 | 1,015,520 / 156,320 / 156,440 | 5.38 / 4.26 / 4.06 |
| 5,245,680 | 5,374,488 / 155,840 / 156,648 | 20.84 / 14.56 / 15.22 |
| 16,654,860 | 16,786,008 / 155,856 / 156,760 | 74.27 / 43.88 / 43.97 |

Each arm uses one PUT and precisely two pack-length logical passes
(hash plus body); there is no source-read reduction here. Wall timings are
local and not production throughput claims. Eight focused race repetitions
confirmed the HTTP caller can return after context cancellation while a
deliberately held test source read drains separately. This is not an
assertion that Go can cancel a blocked local file read.

Prefer the standard pipe for subsequent integration experiments. Retain
the held source until the producer actually drains, and keep each retry's
reader independent. Internal request replay, early successful responses
from a real provider, concurrency policy and production ownership remain
out of scope. No product default or wire-format proposal.

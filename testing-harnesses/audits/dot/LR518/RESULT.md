# LR518: bounded concurrency for small requests behind bulk reads

[Polars' December 8, 2026 engineering report](https://pola.rs/posts/fast-object-store-reads/)
uses an in-flight byte budget to find the throughput knee, separately
from pipeline backpressure and request throttling. ZeroS3 already
adapts prefetch and range size to link estimates, but its native
transport shares eight concurrent requests per remote store. This
experiment isolates admission and queue order, not Polars' controller.

Event model: eight slots, finite shared transfer bandwidth, explicit
time to headers and varied file-backed-range sizes. The model does not
represent TCP, disk, decode, live link estimation, provider limits or
retry effects. Compare FIFO with request priority, one/two static
reserves, a link-informed byte cap, priority after at most four small
admissions per bulk admission, and a short-lived conditional reservation.
Same request sizes, exact arrivals and counted completions in every cell.

- A permanent reserved slot slows bulk-only completion 17% on the
  800 MiB/s, 100 ms lane; reserving two costs 23%. This is not harmless
  headroom.
- Strict demand priority cuts small-read p95 40–77% in the four
  immediate-bulk/mixed lanes, but increases total completion 20%
  in one staggered 125 MiB/s lane.
- The four-read sharing policy eliminates that total-time reversal,
  but gives back much of the small-read win on staggered traces.
  Conditional reservation adds little beyond that priority.
- A small byte admission cap bounds queued payload but can make
  bulk-only completion 58% slower. It should not be confused with
  Polars' measured, adaptive budget.

Do not change defaults on this model. Test the most useful tradeoff
with the real Go HTTP range client on a locally paced origin before
considering a production-aware experiment.

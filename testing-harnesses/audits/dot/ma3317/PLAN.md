# MA3317: Reuse signed DF99 transfer scratch without changing transport

Authority spooling copies through a new generic 32 KiB buffer per
closure. Batched import allocates a full 1 MiB signing block even
when the entire decoded request is much smaller. Price two
independent changes: borrow the existing size-class spool buffer,
and size only the batch's temporary block to the lesser of
decoded bytes and the unchanged 1 MiB protocol frame limit.

Preserve closure budgets, framing, HMAC, exact request ordering,
byte counts and final outcomes; no changes to client admission or
spill lifetime. Measure signed replicas, exact content, authoritative
versions and transfer stats. Count actual buffer requests separately
from whole-process cumulative allocations and timing. Ensure the
lost-reply and partial-failure cases remain covered.

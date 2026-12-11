# LR521: separate verified read units from page-cache granularity

[Apache Doris' 2026 range-read work](https://github.com/apache/doris/issues/67611)
separates specific data-page reads from much larger cache blocks
and treats missing ranges independently. [ObjectCache](https://arxiv.org/pdf/2605.22850)
also organizes object-store transfers around what the consumer
needs, in a different LLM-serving workload. Neither is a reason
to reduce ZeroS3's authenticated verification units.

Four actual release trees are split into 16 KiB fragments. The
model compares aligned raw units with variable-size compressed
extents versus 8/16/32 KiB transfer pages and a common capacity.
Decode verifies exact compressed bodies; the physical record
layout is estimated, not ZeroS3's real pack layout. Charge 64 bytes
of approximate per-page overhead and count contiguous missing
runs separately from bytes.

In all ideal raw cells 8 KiB buys no bytes or calls against 16 KiB.
For compressed cold ranges it fetches 37–43% fewer modeled bytes,
with the same coalesced run count. At 2 MiB cache and mixed
reads, one cell instead needs 1.88x runs despite fewer read bytes.
Native [MA1547](../MA1547/RESULT.md) saw a smaller sparse-byte win
and meaningful request/latency tradeoffs. Do not promote a global
width or exact-range bypass from the model.

# MA2925 · Confirmed deterministic authority handle retention on close

On ext4 with 256 genuinely published groups, three stock
reader opens/explicit closes left 256, 512 and 768 group
handles retained. Store objects were held alive; no GC or
process limits were changed. The candidate returned to zero
handles after every close, including the original writer.

All 144 signed reads on fresh opens matched, grouped files
were byte-identical, and concurrent read attempts completed
normally before close or returned the closed-store error,
without reopening any descriptor afterwards. This affects
repeated open/close in a long-lived process, not normal process
termination. No claim about system-wide exhaustion or quotas.

[MA2927](../ma2927/PLAN.md) qualifies the standalone cleanup
with independent surviving peer, race, and both Linux builds.

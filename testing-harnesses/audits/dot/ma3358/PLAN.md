# MA3358: combine proven prune changes on an exact DF103 base

Compose current-owner streamed frames and idle memo guard
(MA3343), fully protected selector (MA3345), and the older
narrow purge witness (MA3331). The 1,857-byte removal
planner is exactly identical across the two pinned owners,
but reuse only the source transform, never the old stamp.
Do not include MA3347/MA3355's experimental planner.

Exercise an actual zero-frame protected plan, then eight
sparse durable frames with 156 kept entries per key, and
byte/history checks after reopen. Same snapshot, memo,
checkpoint and authorization semantics; normal/race, both
architectures and exact reverse required.

# MA2077: real decoded frame buffers under a controlled soft budget
Build a valid native XD envelope from repeated fragments of a public
curl release source member with a short copy in every frame. This is a
constructed 512-frame object, not a claim about default planner
admission. Full native target reconstruction (16,908,288 B) was exact.

The existing soft-8 MiB policy saw 4,316,921 charged bytes and retained
all 512 frames, though their estimated live backing capacity totaled
24,628,540 B. The exact-capacity simulation, with the same FIFO and
minimum 16 frames, peaked at 8,370,560 B and evicted 338 frames.
This quantifies the tradeoff under pressure, not actual RSS or read
latency. A read-cache accounting change should keep the soft minimum
and allow correct re-decode, not change frame/coding selection.

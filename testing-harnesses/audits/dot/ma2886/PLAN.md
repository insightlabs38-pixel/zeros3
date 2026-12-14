# MA2886 — Fuse grouped-authority seal serialization without changing bytes

The native writer separately allocates the seal payload, wraps it in
a full frame, then outgrows that buffer when appending the trailer.
Compare stock, exact payload reserve, and one pre-sized frame+trailer
buffer on the exact native DF91 groups saved by MA2885. Preserve field
order, varints, record SHA, CRC32C, and trailer pointer. Every natural
sealed frame must match the actual synced file tail, not merely another
encoder. Include a small-frame control. No durability or fsync policy
change, no full publication latency claim from this kernel.

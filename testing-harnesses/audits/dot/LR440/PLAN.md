# LR440: price the existing preset dictionary by batch geometry

[ByteTier §4.2](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf)
applies already staged data to a separate capacity path.
[Nexus §7](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-gracia-tinedo.pdf)
separates small foreground event writes from larger compression batches.
Neither warrants moving ZeroS3's compression, changing its retry semantics,
or copying their throughput claims. LR300 already tested the separate MINOS
lifetime hypothesis, so do not repeat it.

The specific same-layout transfer: ZeroS3 already stages an ordinary DEFLATE
preset for small records, but tests one 16 KiB context. Do smaller contexts
actually repay copies sooner on natural dense packs, and does that survive
reopen? Freeze ordinary native packs of individual 1–4 KiB release source
files. Replay stock 16 KiB, independent DEFLATE, and 4/8/32 KiB
context limits on clones of the source. Same cover algorithm, exact
encoder and store scope. Record allocated bytes, context copies/writes,
process CPU, signed small and medium replay, and deep Verify. Separate
a region where independent coding wins, and price native compression
work, not just a dictionary payload estimate. Hold any adaptive switch
until a fresh cohort replicates.

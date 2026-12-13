# LR773: recheck concurrent contenders without coarse conflicts

Use the serial-writer prototype in LR772 with eight callers
that all hold the same initial published boundary. For one
key, exactly one caller and journal row should win. For eight
disjoint keys, later checks should not conflict just because
earlier siblings advanced the journal. Compare both v1 and
J2 layouts, and check byte identity and version count.

These are native concurrent controls on a test-only proof,
not a protocol or evidence that a normal batched writer
would retain its throughput with this serial callback.

All four focused and all four race lanes passed. Each
eight-way same-key arm produced one visible journal append
and seven conflicts; the eight distinct-key arm accepted
all eight, with the exact eight versions and bytes. This
validates the observed serial callback under contention,
not network amplification, fairness, or native batched
throughput.

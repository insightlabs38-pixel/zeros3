# MA3672: avoid duplicate buffers for large ZIP stored entries

Large naturally singleton ZIP batches still write through
a worker's temporary output buffer before copying again.
A full-size STORED segment also copies a whole verified body
range through read-ahead into a second buffer. Compare two
separate guards: emit singleton batches directly, and skip
read-ahead for stored spans at least as wide as the batch
window. Do not stream a partially read stored entry: the
entire original strict ReadAt still finishes before the
writer sees that segment. No change to underlying bytes,
format, authentication or ordering. Price actual ZeroS3
reconstruction of a mixed archive with an authentic wheel
bundle stored verbatim, plus small and direct short-read
controls; race the same byte oracles.

The direct writer arm is limited to STORED singleton spans
at least 16 MiB. DEFLATE singletons still get the original
per-worker decoder context and ordering; no change to its
scratch, accounting or proof ownership is implied.

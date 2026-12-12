# MA2370: do not plan through a partial index for whole records

Clean placement of the existing partial-range test before any sidecar lookup. The same whole header+payload byte range and the same verified partial range are planned. Native dictionary reads retain their existing verified sidecar lookup. Test blocked DEFLATE with cold zero sidecar bytes, native dictionary retention and signed partial controls; require exact reapplication, producer identity, focused and race tests and both Linux builds. Pending native validation.

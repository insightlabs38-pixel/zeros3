# MA2370: do not plan through a partial index for whole records

Clean placement of the existing partial-range test before any sidecar lookup. The same whole header+payload byte range and the same verified partial range are planned. Native dictionary reads retain their existing verified sidecar lookup. Test blocked DEFLATE with cold zero sidecar bytes, native dictionary retention and signed partial controls; require exact reapplication, producer identity, focused and race tests and both Linux builds. Pending native validation.

## Qualification

Patched engine `10717c02ac38a41ad4de212da22c2b5e178e0120`: 9 focused and 4 race tests, including exact signed native and blocked-DEFLATE whole and short reads with reset parser state. The dedicated signed case made 1,152 exact requests in each build. Whole blocked-DEFLATE did not populate the verified-span cache; native dictionary loads and all necessary partial lookups remained. Exact patch reapplication, producer stamps and both Linux builds passed. No full suite, format change, upstream edits, ARM execution or throughput claim. Reproduce via `bash ma2370/run.sh`.

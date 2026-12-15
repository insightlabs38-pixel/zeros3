# MA3580: bounded verified scratch in default prefix worker
Reuses the existing pack decoder's private buffers only
in a background reader which consumes bytes synchronously
into SHA-256. Starts at 2 MiB and more than eight source
refs, discards the arenas on entering a smaller part, and
leaves prefix revalidation, CAS fallback and all formats
unchanged. Independent from parallel assembly optimization.

Nine ordinary and eight runtime race groups, producer and
both Linux builds passed; patch applies and reverses exactly.
Actual signed first-part replacement retained only the new
SHA prefix in three physically checked loose/raw/compressed
layouts; both complete and rebooted whole/seam range reads
were exact. Default DF78 replacement, abort, race and paged
reopen proof controls also pass. MA3576 has the isolated
worker allocation savings; MA3582 measures the signed whole
workload independently. Do not infer broad latency.

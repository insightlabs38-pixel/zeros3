# MA2024: qualify per-fill disk serialization scratch on DF80/DF81
Base `4074ce8cc838b1dfee37962979978d1adcefa1ea`; original engine
`35aa81b3156f777d4d929b35fd3ea93998caff60`; patched engine
`0e33e4737b58b38066f143aa372e4b08c996b561`.

Each disk-cache fill goroutine and each scan seed can reuse its own
byte slice across calls. All existing reservation, statfs, checksums,
offsets, eviction and error behavior remain. The slice never becomes
a cached page. Direct allocated file content is byte-for-byte identical
including an overwritten page and a partial page. The signed whole
reads, deep verify and persistent reopen replay exact bytes.

MA2020 measured 24.64→20.04 MB allocated for four cold signed reads
and 86.31→72.36 MB for deep verify, including both test endpoints.
Those are temporary allocation totals, not steady RSS or CPU;
request byte counts were unchanged.

Five focused tests, four race checks, and both Linux builds on
the current pinned base. Standalone patch; regenerate source proof
when combining with other audit patches. No production release change.

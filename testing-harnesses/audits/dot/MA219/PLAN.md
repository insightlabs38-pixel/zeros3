# MA219: Allocation audit of the full and delta bundle readers

Scope: parse and verify functions in 16b/16c, across imports and verify.
MA27 optimized export-side collection; do not repeat it. Three
independent suspects: unconditional successful-path digest formatting,
fixed 256 KiB payload and decode scratch even for small/raw or empty
streams, and 1 MiB outer buffering for any stream. Do not change file
format, signed hash chain, per-record and footer checks, publish order,
manifest proof, base references, bounds or parsing error categories.

Compare independently paired diagnostic-only and scratch-only, both,
and the two smaller read buffers after both. 5 sizes/classes (tiny, wide,
raw, compressed, mixed), full/delta and physically reopened ext4 versus
fragmented in-memory streams. Digest full verified record/refs order
and compare exact stats. Identify repeated fixed initialization versus
high-cardinality savings. Run pinned bundle and changes-only native
qualification under race. Prefer retaining existing buffering if read
calls or workload-specific timings regress any broad case. Preserve a
tested noninstrumented selected patch or a measured negative record.

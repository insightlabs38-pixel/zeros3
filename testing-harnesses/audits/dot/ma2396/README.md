# MA2396: planning writer counts and bulk envelope append

On the integrated DF84/85 pin, `rgBlob.Write` returns zero after consuming the input; existing windowed encoders check error and not the count, so this is an interface mismatch, not evidence of corrupted existing output. A count-only patch and a count-plus-bulk-append candidate are compared separately. Preserve every manually aligned/full-sized piece boundary and backing payload, with the planning CAS writer as independent reference. Check actual windowed encode/restore and standard writer consumption. Sweep 2/30/32/128/1024 KiB append units; the widest lanes test pressure, not measured frequencies or whole planner speed.


## Result

The stock writer stored all 524,321 test bytes, but a standard copy received zero and returned a short-write error. Both corrections restored the count. All three paths produced the same alignment and per-piece digests against the independent planning CAS writer. The engine encoder produced the exact same 213,543-byte envelope and 23 pieces in every arm, restoring the same target.

Seventy-five writer-only benchmark samples show no reason to select bulk appends by default. Chunk sizes up to 32 KiB allocated essentially the same bytes. A 128 KiB write shape allocated 6.2% more bytes despite fewer allocations, while 1 MiB writes allocated 19.2% fewer bytes but did not show a consistent timing benefit. These are synthetic writer shapes and timings were noisy, not an optimizer throughput claim. Qualify only the count correction in MA2399.

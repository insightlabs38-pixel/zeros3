# MA3152 — keep the physical-proof buffers per scrub worker, not per pack

DF95/96 verifies each pack from fresh bytes. The existing verification reads
allocate a 256 KiB stored-payload buffer for every pack and a second buffer
when it needs decoded bytes. A scrub worker cannot retain either slice
after a pack: its diagnostic callback stores pack metadata only and has
no accept callback. Reuse those exact buffers across jobs in that worker.
No replacement by cached verification, cursor change or buffer sharing
across workers. Keep original verification, block checks and file reader.

Measure actual native cumulative allocations during repeated healthy scrub,
plus A/A in the same alternating schedule. Require at least 20% fewer
allocated bytes for narrow and mixed groups, with near-parity or better on
the wide control, which retains the existing reader size. Include generated narrow/raw,
mixed compressed and nearly max-size record controls; count identical
reports and file bytes. Validate durable signed cold fixtures and existing
repair and corruption groups under race. Do not claim peak RSS (worker
ownership differs) or cold-I/O benefits based on a warm repeated fixture.

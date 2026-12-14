# MA2885 — Native DF91 group seal allocations were not fully accounted for

On closed DF91, built 24,000 real published pin records through
the authority path on verified ext4; the groups use the unchanged
one MiB default. Exact-size seal payload reservation used 0.361×
CPU and 0.207× allocated bytes. Reserving the validated descriptor
count cut the entire group index reload to 0.705× CPU, 0.737× wall,
and 0.557× allocated bytes. Every arm won all seven paired comparisons
for CPU and allocation. These are separate serializer and group-index
metrics, not whole-store startup or HTTP throughput.

Native group bytes, all choosing-frame locations, exact seal payloads,
and 96 signed range responses matched. [MA2889](../ma2889/PLAN.md)
qualifies the independent bounded read/write reservation on the exact
DF91 source. Both remaining serialization and rewrite probes can
restore just the native fixture via the seed-only runner if needed.

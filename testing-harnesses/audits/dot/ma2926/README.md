# MA2926 · Direct counted authority listing removes most temporary allocation

On three real 24,000-pin ext4 states (grouped-only, mixed loose,
and 90%-retired with loose shadow files), a direct counted list
cut allocation 90.1%, 89.2%, and 92.0%, respectively. Median
component CPU fell 47%, 47%, and 52%. Every paired allocation
and CPU run improved. The one-pass growing variant also helped,
with weaker allocation savings; its slightly lower tomb-only
timing does not outweigh counted's footprint advantage.

All sorted digest lists, 144 signed survivor reads, and physical
group bytes were exact. This is the authority listing component,
not whole Verify, GC or remote throughput. Preserve the test
with `bash ma2926/run.sh`. [MA2929](../ma2929/PLAN.md) qualifies
the standalone patch against an independently computed logical
roster, native faults, normal/race, producer and Linux builds.

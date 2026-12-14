# MA3240: Remove redundant upload-chunk work in exact reachability

When no root observer is attached, upload parts currently allocate
a filtered chunk slice, decode every valid SHA string twice, and
format a subject even when no issue is reported. Test validating
each original reference once and accumulating the same binary digest
and direct-root counters, with diagnostic subjects built only when
needed. The observed route deliberately stays unchanged so it still
owns its filtered slices. Check malformed input, ordered issue parity,
direct authority classification, full reachability and observer parity.
Do not weaken or skip a proof.

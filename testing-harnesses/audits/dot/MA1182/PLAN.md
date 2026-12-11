# MA1182: where large tier moves actually spend their time

MA1176 and MA1177 are read-only improvements; MA1178 isolates staging
allocation but not the bottleneck for much larger applied batches.
Attribute actual CPU/allocation and bytes to dry plan, physical copy
and fsync, verified target re-open, locator publication, final reload,
and already-moved repeat. Use owned native stores on the same read-only
DF69/70 source, widen pack count without inflating payload by the same
factor, and instrument only existing correctness boundaries. Compare
single-pack, 32-pack and a wider small-pack lane. Do not remove or
coalesce verification/sync on the strength of counts; use the result
to find whether repeated all-pack/source searches still matter once
verified I/O is charged. No speculative combined patch or deployment.

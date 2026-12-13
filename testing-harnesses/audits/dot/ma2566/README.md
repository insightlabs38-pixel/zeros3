# MA2566: qualify the two independent full-Verify allocation cuts together

Start from sealed MA2557 and apply the code-only MA2561 (avoid unused
manifest liveness digests in Verify) and MA2562 (sort and collect
only real representation proof jobs). Verify the effects separately
and together on one identical 120k-root native fixture with four
logical variants and duplicate stock arms. Compare complete reports
and cumulative allocations. Run dedicated finished native
inline/representation and ordinary damaged closure tests and races.
Neither lightens the underlying physical proof, changes cache
policy, or alters GC's complete live indexes. Seal only after the
two separate tests and their full interaction are certified.

All 15 full deep reports matched exactly on the 120,000-object
fixture. The two stock medians both allocated 232.2 MB; indexes
alone 211.3 MB; job selection alone 216.0 MB; both together 195.2 MB.
That is about 37 MB (16%) of cumulative allocation, not measured
peak RSS. Wall medians were 436/380 ms in stock and 314 ms combined
with wide control variance. Six focused groups passed including
real represented/inline stores and existing damaged proofs.

All five selected race groups also passed; no altered producer
source stamp is claimed for this code-only artifact. MA2567 seals
the same logic separately after verifying provenance.

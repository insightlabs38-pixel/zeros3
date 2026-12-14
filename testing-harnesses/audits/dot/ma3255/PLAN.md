# MA3255: Distinguish no background fills from no serving interference

DF96 disables background offers and door sightings. The shared
cache get path still sets CLOCK ref bits and advances adaptive
hit/miss windows. Source inspection says this can change the
victim and throttle without an optimizer admission. Verify on
the unedited DF95/96 engine with real signed foreground GETs
and real background materialization, keeping response bodies
exact. Deliberately choose a small two-entry shard to isolate
the ordering witness; no production-tail or security claim.
Only consider a policy-neutral probe after measuring the tradeoff.
 Future check: adaptive windows CAS the latest snapLooks against an earlier caller snapshot, then swap hit/admission snapshots separately. Before changing accounting, test whether concurrent closers can publish stale windows. Source inference only; keep it distinct from the background-policy witness.

Preserve the existing DF96 contract that reportable hits include
successful warm background reads. If the stock witness holds,
decouple serving adaptation inputs from background statistics
instead of hiding those reads. Treat CLOCK recency independently,
keep TTL/length/retirement proofs, and do not use “does not admit”
as a proxy for background: foreground serial readers may also
not be allowed to admit. Test overlap as well as interference.

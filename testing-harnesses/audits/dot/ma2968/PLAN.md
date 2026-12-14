# MA2968 · Port the qualified audit portfolio to integrated DF92/93

Replay the qualified MA2965 patch's non-generated body onto the
exact DF92/93 overlay. The sole overlapping body hunk is the
authority reachability constructor: keep DF93's authoritative
successful listing for stats while retaining the audit's sorted
wide routing and compact completed state. Regenerate source map
and producer source once; keep producer closures unchanged.
Re-run the prior focused native and race proof, plus the combined
DF92/DF93 inventory, stats, query oracles and new owner tests.
Run the integrated oracle itself in the separately selected
retire-all mode and build Linux amd64 and arm64. Do not copy old
timings or treat passing old branches as new qualification.

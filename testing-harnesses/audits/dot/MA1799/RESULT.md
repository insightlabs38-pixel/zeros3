# MA1799: does native online maintenance preserve exact bounded ranking?

Test-only follow-up to MA1797 on 192 actual sealed packs, leaving four held candidates. The online selector must prioritize fully dead packs before expected freed bytes, unlike ordinary offline repack. Generalize the bounded heap with that priority and preserve original order on all score ties. Compute deferred-source bytes as the total less selected sources; the existing space-floor check still runs.

Native online selector produced exact ordered candidates **and every report field** for caps 1/8/16/32/unlimited; cap8 selected 8, deferred 180 for 5,558,840 source bytes, and left 4 held untouched, identically in both versions. The cap32 lane also covers fallback. This tests selection with a real store and does not assert a full maintenance throughput increase or change online product code. The budget-by-rewrite-byte branch is deliberately unchanged.

Reproduce: apply MA1797's generator and then this generator to a disposable pinned DF79 root, gofmt, add this test, run `go test -short -v -count=1 -run '^TestMA1799BoundedMaintenanceNative$'`.

# MA4698: retain the native binary live set in offload planning

MA4686's lazy cohort labels did not meaningfully improve latency.
This distinct test-only variant retains the same reachability observer,
ordering, fail-closed check and plan, but passes the binary digest
tables directly to pack usage. Stock materializes two hex maps, builds
another string set and parses it back into a digest table. Require the
same real pack IDs, prune cohorts, sizes, group ordering and exact
offloaded bytes on wide/ordinary and ignore cohorts, normal and race.
If useful, add independent authority and inline-manifest holdouts before
considering a clean patch. No production or policy changes.

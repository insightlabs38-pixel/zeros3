# MA252 complete: reuse only freshly authenticated snapshot manifest parses

**Selected ordinary audit overlay.** Diagnostic root membership still loads and SHA-verifies every authoritative manifest occurrence. When two or more valid snapshot descriptors are already present, a request-local map can reuse the parsed chunk rows for a matching fresh digest. A miss keeps native parse/check/error ordering. The memo has at most 128 entries and a 2 MiB charged ownership limit; noncanonical digest-width rows are returned but not retained. No changes to Verify, GC, the serving cache, wire data, or stored bytes.

112 lab scans and 84 exact paired reports across stable JSON, changing binary, wide binary and one-shot stores. Wide lab read all 120 bodies in each arm, and memoization reduced parses 120→15. The selected exact mode only caches the snapshot pass and never allocates a memo on one-shot scans.

| Exact report | Stock → selected cumulative heap | Paired wall | A/A |
|---|---:|---:|---:|
| Stable JSON | 1.41→1.26 MB | .732× | .945× |
| Changing binary | 1.77→1.47 MB | .786× | .735× |
| Wide binary | 1.27→.77 MB | .619× | 1.193× |
| One shot | .394→.394 MB | .857× | .908× |

Same typed membership output everywhere. Fresh rereads still report altered/corrupt bodies despite warm memo entries; the explicit size guard leaves oversized projections uncached. Focused native/race, standalone build and file vet passed. These are local diagnostic figures, not server-wide throughput claims.

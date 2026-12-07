# MA450 v2: qualify the graph sizing change on DF49 and the audit chain

The raw DF49 experiment identified the live-graph manifest count early enough to reserve its manifest/UUID structures once. This forward diff changes only that existing capacity hint, adapting the context where the audit overlay stores UUID membership. It keeps the above-131,072 fallback unchanged and waits for the first verified root. See [original sizing experiment](README.md) and [the guarded A/B](V2.md). The separate insert-only growth idea is not included.

- Forwarded onto MA449 alone: exact source SHA . Native graph, pack counts, P3 reference and real mark passed; targeted race and vet passed.
- Forwarded onto the selected MA449+MA451 chain: exact source SHA . All nine DF49 tests, the native 4,096-object mark, the two port-specific tests and the authenticated zlib range and seam tests passed. The combined focused tests, two targeted race tests and Go vet passed. This is not a full root suite or a production speed claim.

Reconstruct [the selected chain](../RECENT_DF49.md), applying this directory's  **after** MA451, and check the exact combined hash. Do not apply the raw-context variant or the clamped v1 diff to the selected chain. Nothing was written to the protected branches.

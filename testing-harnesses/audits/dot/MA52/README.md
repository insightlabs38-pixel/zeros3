# MA52 exact authority recovery with bounded streaming scratch
**EFFECTIVE for recovery allocation.** The three patches preserve trusted peer scope, validation, physical proof, and authority publication. They do not change the wire, stored data, or recovery decision.

| Scope | Stock → candidate |
|---|---|
| 5.9 MB actual signed recovery, loose records | 21.14 → 15.60 MB allocated with stream scratch alone |
| Same signed recovery, grouped records | 21.10 → 15.55 MB allocated with stream scratch alone |
| 512 × 257 isolated component lookups, late hits | 20.19 MB → 19.59 KB allocated |
| Same lookup shape, oversized request map | 20.19 MB → 20.19 MB; full text fallback |
| Existing 8,192-alias discovery, just 4 distinct body records | 36.70 → 36.69 MB allocated; little native discovery change |

All 80 independent membership checks matched. Nine paired native process runs over stock, stream-only and combined reproduced the same scoped discovery, 5.9 MB received, 42 verified components, next record generation, and exact whole/range bytes after reopen. The independently isolated saving on native stream came from the response buffer; per-piece typed proof was validated in the combined path but not separately credited with the native allocation gain. Existing scoped refusal, brute-closure comparison, representation, multi-base snapshot and recovery suites, focused race and one-file build passed.

Allocation samples for the signed recovery include both client and in-process peer. The narrow component benchmark is not an estimate of savings for a manifest-heavy or alias-heavy store. No claim of lower end-to-end latency or disk use.

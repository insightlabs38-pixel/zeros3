# MA13: Request dispatch, multipart claims and verified replay cache

**EFFECTIVE in targeted native experiments.** Source reviewed in full: Q1 lines 23921–25880, isMultipartChecksum through parseListObjectsV2Query. Performance pin: 133703d6d8a8d7c6c6eccf4218b88877ae15ab36. During qualification DF32 closed, with this source slice byte-identical after its one-line shift. Selected diffs also tested on DF32's actual source pin 923d85ad260e35c603cdb0a66255267dc7682605; no changes made outside the audit archive.

| Independent change | Strongest measured result | Where it matters |
|---|---|---|
| Multipart composite check | SHA-256: 77.94 → 44.99 ns, −42.0% paired; 51 B/2 allocs → 0 | This check processes the XML completion header, not object bytes |
| Short continuation encode/decode | 95-byte decode 224 → 96 B, 2 → 1 alloc, −23.1%; 13-byte decode −32.6% | Opaque key token and decoded output unchanged; longer keys use original algorithm |
| Reuse LIST semantic query | Minimal signed lane −5.6% and 101 → 99 allocs; rich 171 → 160 allocs | Full signed in-process handler on an empty bucket; rich time highly noisy |
| Contiguous bulk-delete roots | 1,000 entries with 2/3 eligible: 25,081 → 24,416 allocs | Missing-key handler benchmark; bytes fell only 0.6%, wall unproven |
| Pin-aware fast eviction | Full unpriced count: 18,498 → 51 B, −91.4%; all pinned 18,432 → 0 B, −74.9% | Direct insertion into the opt-in verified cache, not signed GET throughput |

- The first cache trial regressed when every resident was pinned: median +15.1%, unchanged 18 KiB/op. In the follow-up it refuses immediately after finding no eligible victim. Multi-victim, tied-oldest and price-function cases still fall back to the original policy; priced wall is inconclusive. Both diffs and controls retained. At byte limit with mixed pins, the selected trial saves 86.5% time and 9,475 B/op at this fixture scale.
- Initial continuation changes altered the long-key code without a clear benefit, so the selected follow-up keeps the original long fallback. Only short-lane wins are claimed; long-key timing is unstable and allocations are unchanged.
- Exactness: 1,400 cursor round-trips, 612 matched checksum text/count combinations, signed V2 XML/token/duplicate/validation tests, mixed pinned/weighted cache accounting, stock one-fsync bulk-delete guard, and four simultaneous signed mixed-version DeleteObjects groups with subsequent signed HEAD visibility checks. Node ordering, checksums/digest binding, XML semantics, fsync and phase order were not weakened.
- Q1 original and initial all-five stack passed the same 35 top-level affected tests. [Qualification summary](raw/qualification.txt) records the final selected stack and focused race runs. No full root-suite or end-to-end WAN claim from this audit.

[Method and limitations](METHOD.md), [reproduction](REPRODUCE.md), [paired measurements](raw/with-followup.tsv). Initial patches are in patches/; cursor-short and verified-pinned in alternatives/ replace their corresponding initial patches rather than stacking on them. Prioritize a realistic opt-in replay miss/pressure profile before adoption. Continue at MA14 multipart/copy on the DF32 pin.

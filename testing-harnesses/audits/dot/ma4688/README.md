# MA4688 complete: clean full pack verification scratch sizing

Standalone DF121/122 patch against `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`.
Sizes the stored/decoded scratch from the checked index; no checks,
hashes, record order, callbacks, pack layouts or policy changed.
The all-raw seal fast path is untouched.

Normal and race passed all 25 selected groups with no skips. Coverage
includes exact full-width raw and blocked records, DF122 seal cuts and
damaged source fallback, DF46/47 carry recovery, compressed corruption,
remote proof and physical layout. Both Linux builds and exact forward
and reverse comparisons passed. Allocation evidence is from the
[separate native A/B](../ma4682/README.md); no general throughput claim.

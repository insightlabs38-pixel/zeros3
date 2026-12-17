# Deferred and active ideas, DF123/124 maintenance slice

- **DOT-I-MA5018**: Prefer an entire eligible provider cohort only where
  native ranked selection and an authenticated current roster demonstrate
  early release. LR1240 found regressions even when current backup pins
  were known; partial progress on a soon-unpinned cohort needs a balance
  and cannot replace the collector's protection check. Smallest next
  test: two real, disjoint source cohorts with count caps and signed
  body rereads, then vary physical member sizes and backup states.
- **DOT-I-MA5022**: A byte-identical publication can consume writer work
  and create a reported progress event. Do not discount all same-ID
  republish events: re-encoding can repair an existing file, which is real
  progress. Test automatic continuations for independently verified
  original identity before reconsidering scheduling telemetry.
- **DOT-I-MA5024**: Map planned carries once and scan pack ordinals
  once under the locks only when retirement fan-in justifies setup.
  Stock retains retirement entries with no currently matching ordinal
  and ignores canceled entries. No ordinal shortcut without proving
  behavior under rebuild, duplicates and crossed publication.
- **DOT-I-MA5026**: Filter already-swapped entries before preparing a
  deterministic unlink list. Price comparator and filter separately.
  Preserve first-error ordering, key identity, signed reopened bytes
  and all existing crash cuts before considering a combined retire patch.

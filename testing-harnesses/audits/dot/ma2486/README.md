# MA2486: combine qualified proof-memory and warm-cache paths on the new preview

On cbc3466 only, assemble the typed/bounded heap and flat grouping from MA2470, the no-owned-page prefetch release from MA2483, and the ordinary trivial-manifest retention cutoff from MA2484. Require green standalone receipts for all three, exact portable combined reapplication, native forced-reread/report, signed cold/warm and targeted race tests. No additive performance or final-lane readiness claim. The unrelated descriptor reuse, alignment experiment, proof budgeting and no-repeat shortcut are not included.

## Result
Exact combined source ed06e2dd951001a3f884a7f0224a7923f0efbffd reapplied with zero fuzz. All nine focused native tests and three race tests passed. The complete old and new candidate families are represented without changing the read/proof semantics of untouched parts. No end-to-end additive speed or whole-suite claim. Reconfirm the finalized owner source before application.

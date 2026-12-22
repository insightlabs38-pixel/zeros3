# 052: Bounded, read-only cost preview (held)

Base: rolling30 on DF135, 6a8f18084021014b79f5b379c56c77554baa746e. Reuse the frozen, hash-verified corpora and native CDC fixtures from [051](../051-reference-screen-research/README.md). The lab preview calls the native reference chooser and encoder, accounting for page and record costs without staging a file. It reserves read bytes before each callback against the remaining 4 MiB per-pack research budget and rejects incomplete previews. It does not replace the existing raw screen, physical savings threshold, verification, or maintenance budget policy.

| Native cohort | Predicted logical stage bytes | Preview read bytes | Elapsed | Above existing 25% raw gain threshold |
|---|---:|---:|---:|---|
| Development | 1,140,237 | 1,637,233 | 209 ms | yes |
| Held-out | 2,512,602 | 3,126,635 | 143 ms | no |
| Mixed | 1,418,803 | 1,637,233 | 154 ms | no |
| Confirmation | 1,224,366 | 1,570,243 | 53 ms | no |
| Random | no candidate | 3,126,635 | see receipt | no |
| Fonts | no candidate | 521,126 | see receipt | no |

All six ordinary controlled stage checks passed, with exact predicted logical size for the four admitted references. Only one family repays the current 25% threshold. The hint overlaps lower-return mixtures, so even an exact preview adds noticeable work to most of those cases. Additional local qualification also encountered a candidate that the existing end-to-end verification correctly rejected; do not enable automatic admission without resolving that quality issue and requalifying native round trips. No silent corruption or published-store impact is established.

A next design would prioritize the existing raw pass, then spend only its unconsumed global budget on a read-only preview keyed to immutable pack identity and actual encoding settings. The current lab's per-pack budget does not establish that global contract. No native change or lowered proof.

Run the accompanying test locally with explicit corpus roots per 051 and Go 1.27.0: `go test -v zeros3.go zeros3_backlog_reference_screen_test.go -run '^TestBacklogReferenceStage51$'`.

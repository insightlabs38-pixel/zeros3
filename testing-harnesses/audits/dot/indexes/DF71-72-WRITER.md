# DF71/72 staging handoff

> **Descriptor patches on hold:** Do not apply MA1400 or MA1403. Their offline scope was not correctly enforced. MA1396 and MA1401 are unaffected. [Scope correction](DF71-72-STAGING-SCOPE.md).

Exact base: `7f46a23d99a45afe261c205eeb7067023cfeaf32`. These are patch and replay artifacts on `audit/dot`, not production branch edits. They do not change the format or the experimental manifest placement policy.
[MA1403](../MA1403/RESULT.md) combines the independent memory and descriptor changes below. It is the standalone alternative to stacking MA1400 on MA1401; use the individual receipt when you want only that scope.

- [MA1396](../MA1396/RESULT.md) releases uncompressed sources once the worker has produced an independently owned encoded result. [MA1395](../MA1395/RESULT.md) observed up to 1.90 MB of otherwise unused input capacity still reachable in a completed native encoded window, with unchanged pack bytes. This is separate from process RSS and B/op.
- [MA1400](../MA1400/RESULT.md) reuses verified worker-local handles only in ordinary offline compressed staging. [MA1398](../MA1398/RESULT.md) shows roughly two-thirds fewer actual open calls across the paired repacks with exact pack IDs. The intended online exclusion requires a separate, explicit gate.
- [MA1401](../MA1401/RESULT.md) is the cumulative memory-only alternative to MA1396. It also releases each payload slot after its synchronous append. [MA1399](../MA1399/RESULT.md) measures 0.51–1.18 MB of otherwise retained consumed bytes at the sampled point, not peak RSS.
- [MA1397](../MA1397/RESULT.md) is retained exploratory code, not selected: local scratch slabs reduced individual clones but did not reliably improve wall time. [Manifest-locality handoff](DF71-72-MANIFEST-LOCALITY.md) documents the separate experimental placement work.

Apply exactly one selected standalone/cumulative patch in a disposable exact-base worktree, not multiple copies over overlapping producer stamps. Each qualified patch includes Go 1.27.0 targeted normal, race, crash-point and Linux build receipts; no claim of full root-suite qualification.

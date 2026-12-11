# DF71/72 staging handoff

> **Descriptor patches on hold:** Do not apply MA1400 or MA1403. Their offline scope was not correctly enforced. Use [MA1411](../MA1411/RESULT.md) for the corrected combined patch. MA1396 and MA1401 are unaffected. [Scope correction](DF71-72-STAGING-SCOPE.md).

Exact base: `7f46a23d99a45afe261c205eeb7067023cfeaf32`. These are patch and replay artifacts on `audit/dot`, not production branch edits. They do not change the format or the experimental manifest placement policy.
[MA1411](../MA1411/RESULT.md) combines the memory and descriptor changes using an explicit offline marker. Use [MA1412](../MA1412/RESULT.md) for descriptors only, or MA1401 for memory only.

- [MA1396](../MA1396/RESULT.md) releases uncompressed sources once the worker has produced an independently owned encoded result. [MA1395](../MA1395/RESULT.md) observed up to 1.90 MB of otherwise unused input capacity still reachable in a completed native encoded window, with unchanged pack bytes. This is separate from process RSS and B/op.
- [MA1398](../MA1398/RESULT.md) shows roughly two-thirds fewer actual open calls across paired offline repacks with exact pack IDs. The original MA1400 patch did not enforce the intended scope; MA1411 adds the explicit gate.
- [MA1401](../MA1401/RESULT.md) is the cumulative memory-only alternative to MA1396. It also releases each payload slot after its synchronous append. [MA1399](../MA1399/RESULT.md) measures 0.51–1.18 MB of otherwise retained consumed bytes at the sampled point, not peak RSS.
- [MA1397](../MA1397/RESULT.md) is retained exploratory code, not selected: local scratch slabs reduced individual clones but did not reliably improve wall time. [Manifest-locality handoff](DF71-72-MANIFEST-LOCALITY.md) documents the separate experimental placement work.

Apply exactly one selected standalone/cumulative patch in a disposable exact-base worktree, not multiple copies over overlapping producer stamps. Each qualified patch includes Go 1.27.0 targeted normal, race, crash-point and Linux build receipts; no claim of full root-suite qualification.

Independent pack-proof candidates: [MA1410](../MA1410/RESULT.md) sizes scratch without modifying any verification gate. [MA1413](../MA1413/RESULT.md) forwards the writer digest to the existing exact all-raw path only under the exclusive direct repack command; it does not change coded or live-online publication. Its scope marker differs from MA1411/MA1412; do not directly stack those standalone diffs.

[MA1414](../MA1414/RESULT.md) confirms the corrected descriptor gate on actual parallel rewrites: every offline worker state and no live-online worker state received a local handle set.

[MA1418](../MA1418/RESULT.md) independently qualifies a bounded slab for the dense staged pack builder with a small-index fallback. The exact 4,096-row cutoff is still experimental; two real-width v2 boundary pairs ran slower. The segment seal's separate small reserve change is under its own qualification.

Each diff is for the exact upstream base, and several include overlapping generated source-stamp edits even when their runtime logic is separate. If integrating changes together, start with a fresh exact-base worktree, combine their intended code changes, regenerate the source stamp once, and re-run identity and affected tests. Do not resolve a stamp conflict by selecting an arbitrary side. No integrated production-branch patch is implied by this index.

[MA1419](../MA1419/RESULT.md) is the standalone segment-footer allocation patch. It retains the single write, byte identity and recovery behavior. The measured large-segment allocation saving (MA1416) survived all fixture pairs; seal-wall times were mixed. Unlike MA1418 it does not revisit any dense-index cutoff.

[MA1424](../MA1424/RESULT.md) is the qualified standalone lazy raw-sampler context patch. It removes eager compressor allocation when a pass only reuses estimates, without changing estimation or the still-open liveness-invalidation issue documented in MA1421/MA1422.

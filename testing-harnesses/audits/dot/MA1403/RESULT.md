# MA1403: cumulative staging ownership and offline descriptor reuse
 
> Corrected combined replacement: [MA1411](../MA1411/RESULT.md). This historical patch remains on hold.

> **Hold this historical patch.** The guard used for descriptor reuse is also set by online maintenance; it did not enforce the advertised offline-only scope. The memory-only MA1401 is unaffected. See [the scope correction](../indexes/DF71-72-STAGING-SCOPE.md).

Standalone exact-base patch for DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Combines [MA1400](../MA1400/RESULT.md) with [MA1401](../MA1401/RESULT.md), not the experimental scratch slabs, sample memo, or physical layout changes. Keep only the payload the writer still needs, and use existing bounded worker-local handle stacks in ordinary offline repack. Verified-raw staging keeps its read choice; the advertised online exclusion does not follow from this patch.

- 18 targeted groups passed normally and with race. The serial/parallel controls retain exact pack IDs on compressible, mixed and incompressible sources, few/many source packs, blocked/relayout fixtures, and clean descriptor lifetimes.
- Two four-worker recovery subcases, inside the second window and before sync, passed normally and with race. Both Linux builds passed.
- Producer keys unchanged. Zero-fuzz source SHA-256 `02fccbbd62dc6d184875581087dea596ac38b3bb4c1781ab0f6b0f67f61aa680`.

This qualifies the combined patch; it does not assert additive timing, allocation or RSS effects over earlier measurements. Apply only this patch to an exact-base worktree rather than stacking the overlapping artifact diffs. Copy both supplied tests to the module root and use the scoped selects in the runner.

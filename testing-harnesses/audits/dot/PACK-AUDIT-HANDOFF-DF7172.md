# Pack-read and maintenance handoff for DF71/72

**Using DF73/74?** [MA1582](MA1582/RESULT.md) requalifies the combined cold lifecycle patch and includes [MA1579](MA1579/RESULT.md)'s direct offload-index assembly. Use the artifact for your exact base instead of stacking source seals.

Base commit: `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Base engine blob: `6eacd949501922ae8a80a1a84cfdabaf6434440a`. All patches are development artifacts on audit/dot; no integration branch was changed.

| Ready patch | Why pick it | Boundary |
|---|---|---|
| [Pack-read allocation bundle](MA1497/RESULT.md) | One patch for bounded cold-preset index scratch, allocation-free warm dictionary lookup, and compact restartable tables. 820 exact signed responses across normal/race modes. | Use instead of the three separate MA1472/1487/1489 patches. Full index and record checks stay. |
| [Compact remote indexes + exact LRU](MA1507/RESULT.md) | Four-byte cache positions and constant-time recency. 384 exact signed ranges over in-process offload across normal/race modes. | Use instead of MA1499 + MA1501 individually. Wire charge remains unchanged. |
| [Empty-prefetch refund](MA1509/RESULT.md) | Skip workers when there are no misses to own; reclaims reservation promptly. | Ordinary-read code unchanged. The fuller lazy-view refactor was held after a demand regression. |
| [Wide raw-sampler ordinal sweep](MA1515/RESULT.md) | Exact same samples, budgets and estimates without a dense array above 512 live rows. | Small tables keep the existing path; no new selection rule or rewrite. |
| [Cold-offload upload bundle](MA1527/RESULT.md) | Remove the standalone pre-read and reuse per-upload multipart buffers. 144 exact signed ranges across normal/race. | Use instead of MA1524 + MA1526 separately. Keeps full readback, bundle naming and multipart thresholds. |
| [Cold-offload planner bundle](MA1534/RESULT.md) | Reuse binary liveness and verified digest bytes. Complete plans, root traces, usage and metadata protection unchanged. | Prefer over MA1533 when taking both planner changes. Separate from MA1527 upload behavior; no grouping or quota change. |

Taking both cold-offload changes? Use the [combined planner + upload patch](MA1540/RESULT.md) instead of stacking MA1527 and MA1534.

Taking the six later read/cache/prefetch fixes together? Use [MA1560](MA1560/RESULT.md); it is separate from the MA1540 offload bundle.

Taking both MA1540 offload and MA1560 read-side changes? Apply [MA1564](MA1564/RESULT.md) instead of stacking them. It uses one exact source seal.

Each artifact was separately qualified. When integrating more than one onto another engine revision, transplant the changes first, then regenerate **one** whole-source producer seal and revalidate the final combined source. Do not blindly stack them: their individual seals describe different tested sources.

Held experiments worth retaining: [raw proof co-read](MA1510/RESULT.md) and [batched windows](MA1511/RESULT.md) cut counted local reads but didn't justify a CPU default. [Prefetch-admission changes](LR511/RESULT.md) could fetch many more unused pages. [Second-stage raw sampling](MA1513/RESULT.md) traded fewer misclassified cases for more reads and did not improve every important byte cost.

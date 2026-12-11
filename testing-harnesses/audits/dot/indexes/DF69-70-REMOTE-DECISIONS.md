# Remote I/O decisions that should not be inferred from a benchmark

- **Do not widen the sparse mask just because one native sweep wins.**
  [MA1253](../MA1253/RESULT.md) found opportunity above the guard; [MA1240](../MA1240/RESULT.md)
  found nearly four times the heap allocation on a larger dense
  persisted-locator control. Keep a full-walk fallback.
- **Do not price active and idle slab memory as the same quantity.**
  [MA1266](../MA1266/RESULT.md) reproduced an idle heap increase despite
  smaller active leases. [MA1273](../MA1273/RESULT.md) narrows the choice;
  short-only wins do not make all mixed cases better.
- **Do not infer foreground prioritization from a bulk scan trace.**
  Reserve/borrowing reduced signed tails in some mixed traces, then
  [native deep Verify](../MA1256/RESULT.md) did not reproduce the benefit.
  Its original active charge did not saturate the shared budget.
- **Do not infer physical I/O or a universal speedup from one-pass.**
  [MA1261](../MA1261/RESULT.md) establishes a file-interface byte count;
  [MA1269](../MA1269/RESULT.md) explains a narrower upload-phase result.
- **Do not treat a small signed body as production-safe just because
  success bytes matched.** [Cancellation](../MA1264/RESULT.md),
  [ordinary retry](../MA1267/RESULT.md) and source-drain lifetime are
  separate checks. Permanently blocked local reads and unmeasured
  redirect/real endpoint behavior are not covered.

These are selection notes for the pinned DF69/70 audit, not product
configuration changes. See the [tested port guide](DF69-70-REMOTE-PORT-GUIDE.md).

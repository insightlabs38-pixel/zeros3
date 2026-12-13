# MA2700: combined verified manifest and delta changes

Apply `replay-addon-manifests-and-delta.patch` after the sealed MA2682
source (`f49307ea8eff969b10a2042093dfc12e7f6a265d`).
Exact resulting engine `c46912a3a8a9f8f4167c541cac37f62c09b258c4`.

Tested patch order: MA2683 one-pass manifest digest/projection;
MA2687 one decode for stored manifests; MA2690 delta counts/bitmap;
MA2692 direct verified binary rows. Other experiments and add-ons,
including typed export scratch, lazy compressors, projection changes
after MA2682, and new scheduling policy, are **not** in this aggregate.

The source map and producer source stamp were regenerated with no
change to producer closure sums. Application uses zero fuzz and
confirms the final blob. Neither older peer capabilities nor on-disk
formats are changed. Timings are in the standalone batches, not
inferred for this combination.

140 top-level focused checks passed, with three explicit scale skips
and no failures. Ten selected race checks and both Linux builds passed.
The scope includes exact exports/imports, interrupted import recovery,
projection compatibility with the separate real peers, and producer identity.

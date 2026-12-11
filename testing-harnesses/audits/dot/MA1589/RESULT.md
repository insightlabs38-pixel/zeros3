# MA1589: combined journal prefix patch, DF73/74

Base `6a060cad098a2347326645d02fff33bf072a0d93`;
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Apply this patch](journal-tail-proof-df7374.patch) to that base
instead of stacking it with [MA1585](../MA1585/RESULT.md).
It includes right-sized hashing plus both cursor proofs in one SHA
pass only when the previous offset shares a final unsealed block,
would otherwise reread at least 1 MiB, and the current proof
cannot reuse that final block whole.

MA1587 measured 30%/22% median process CPU savings on actual
~5.9/7.2 MB journal holdouts. Smaller and sealed histories
retain the one-proof-at-a-time routing. This qualification matches
the incumbent through a real 1,420-op journal, checkpoint, continued
appends and seal, plus seven routing controls. Three normal and
two race tests, zero-fuzz application, both Linux builds, source
seal and unchanged producer checksums. Neither cursor digest nor
storage format, previous-frame checking, lineage, or checkpoint
verification changes. No integration branch modified.

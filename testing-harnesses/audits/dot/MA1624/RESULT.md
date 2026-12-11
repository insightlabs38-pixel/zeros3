# MA1624: shared multipart leaf reuse in journal replay

Based on DF73/74 `6a060cad098a2347326645d02fff33bf072a0d93`,
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
Use [this patch](multipart-page-shared-leaf-df7374.patch) instead
of stacking with MA1622 or MA1618.

Keep the existing current-roster fast path and MA1622's bounded
whole-roster memo. Distinct rosters can also reference an already
verified leaf. The replay-only leaf memo holds at most four
leaf slices; admission requires a second sighting. Keys are the
exact leaf digest and expected row count. New leaves are still
read and verified normally; the current root, ordered ref
lengths and total are checked as before. The memo is dropped
once replay finishes. No new format or setting.

[MA1623](../MA1623/RESULT.md) isolates the addition in actual
signed uploads: 24 -> 16 page reads and 14% less allocation
when the first chunk changes; 24 -> 14 reads and 50% less
allocation when the last chunk changes. This is a repeated-leaf
workload, not a general startup-speed claim. The unchanged
unique-leaf control is in [MA1621](../MA1621/RESULT.md).

This clean combined patch passed five focused tests, four race
tests, both Linux builds and zero-fuzz patch application. Each
mode covered 26 exact signed list/range responses, including
12 across distinct three-leaf roots after J2 restart. The
producer checksum table stayed identical; the engine stamp was
regenerated. The test uses helpers from MA1622 and MA1618.

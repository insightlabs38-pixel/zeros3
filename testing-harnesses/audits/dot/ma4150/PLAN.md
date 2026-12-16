# MA4150: larger record-width and archive-compression controls

MA4122's preliminary normal result makes physical record width a better
lead than a second presence cache. Reuse the pinned two 2 MiB slices each
of F32 OLMo base, F32 Pythia and BF16 OLMo Instruct. Keep the logical
model plane width at 256 KiB. Compare physical production CDC and fixed
16/64 KiB record outputs. Run identically staged arms without versus with
explicit compression of live packs, proving signed current output and
native closure after reopen. Verify uploaded logical IDs, actual stored
record widths, number of raw versus compressed component references,
ext4 bytes, and verified codec demand for dense/wide as well as small ranges.
This is not a standalone default or a retention-sharing result. A narrow
raw-layout gain can disappear at the same physical extent once records
compress less or consume more descriptors. Continue to hold pending race.

Reconcile file-length and allocated-block movement separately for
packs, body descriptors and the other store files. Increased record
count can move space from payload into descriptor/file rounding
costs even when the served window and member digest stay fixed.

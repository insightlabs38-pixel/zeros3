# MA263 complete: use 32-bit modular ends on wide binary serving indexes

**EFFECTIVE in the wide native cohort.** Extends the MA266-selected source after MA262. A binary serving manifest at least 16,384 references now stores 32-bit windows of absolute cumulative ends plus one 64-bit absolute end per 128 validated chunks. A block spans at most 32 MiB. For the normal block case its low words are ordered; a block crossing a 4 GiB wrap subtracts the block origin before search. Adjacent low-word subtraction modulo 2³² recovers the exact positive chunk length without that search. Narrow and JSON manifests keep their existing 64-bit lane. No stored bytes, limits, cache expiry, or verification change.

| Native fixtures | Paired lookup candidate/stock | Paired sequential candidate/stock | Charged one cache entry |
|---|---:|---:|---:|
| 16,384 rows, 2 width distributions | .889–.924× | .931–.943× | 656,326→591,878 B |
| 16,385 rows, 2 width distributions | .834–.871× | .905–1.003× | 656,366→591,922 B |
| 65,536 rows, 2 width distributions | .770–.856× | .966–1.015× | 2,622,406→2,364,422 B |

Table uses the longer native confirmation with independent A/A arms. Shorter scan receipts exhibited noise; repeated sequential loops resolved the conspicuous outlier. Fixed block-local ends (earlier lab) had some slower scans; the selected modular lane covers sequential length in two loads and an unsigned subtract. Narrow objects have no resident saving and use the same stored view. Synthetic probe locality does not justify signed throughput claims; the signed replay is for exactness.

Native tests compare every digest, coordinate and length for both widths, including threshold−1/threshold/+1, range boundaries and wrap. After reopening a real scratch store, a signed 4 GiB+ logical object backed by two verified chunks returned byte-identical 206 ranges below and above the wrap, on a block boundary, and at EOF; its full object digest was streamed as part of setup. Unchanged producer identity, composed normal/race, standalone build and vet passed. No on-disk storage savings claimed.

# MA1122: one-column state for one physical Parquet page

**Preserve the measured allocation result, then qualify the tighter clean implementation.** The experimental path initializes only the touched column when a range is wholly inside one already-validated data/dictionary segment and the recipe has at least 64 columns. Bytes reconstructed, codec and source fetches are unchanged. End-to-end signed receipts cover real PyArrow-produced 512-column nullable dictionary Snappy V1, 768-column nullable plain V2, and a 12-column control. These are generated schema stress fixtures, not production replay traces. The seed, writer pin and output hashes reproduce them.

| Fixture | Candidate / control allocated bytes | Candidate / control process CPU | Native single-page probes |
|---|---:|---:|---:|
| 512-col Snappy V1 | 0.902× | 0.941× | 80 |
| 768-col plain V2 | 0.863× | 0.884× | 80 |
| 12-col Snappy V1 | 1.012× | 1.142× | 16 (guarded out) |

Three rotated comparisons used 64 isolated signed ranges per arm, not necessarily full 4 KiB. Normal and race verified all signed source bytes and identical local physical fetch counters for every probe and all 48 boundary straddles; whole-file and Verify controls passed. Allocation gains are attributable to avoiding the wide state table. CPU is less stable; the narrow control, which never entered the branch, was slower in this sample, so do not promote the CPU figures. MA1124 tests a simpler column-base index rather than a distinct state pointer/check on every column access.

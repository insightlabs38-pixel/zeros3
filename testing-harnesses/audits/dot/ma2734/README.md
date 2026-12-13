# MA2734: reconcile identical replacement pack IDs in one pass

The incumbent scans the doomed list per successful publication and
clones a suffix whenever the output is the same pack. This candidate
records output identities during staging publication, then matches the
same first still-selected source per tier/ID before the existing exact
readback gate. No change to payload verification, deletion or ordering.

All 900 controlled list/skip comparisons matched. The real repack
staged 28 outputs in two tiers, preserved 14 original pack identities,
removed 14 superseded packs and reopened all 56 exact payloads.
Five focused tests and the same five race tests passed.

On the isolated 32,768-source case with 256 nonmatching outputs, median
reconciliation fell from roughly 70 ms to 1.05 ms. The match-heavy
case removes the stock repeated suffix allocations. Setup/allocation
accounting is noisy in short benchmark iterations and timing at the
24-source control is near the sub-microsecond noise floor. Neither case
establishes a whole-repack speedup or justifies a default change.

Reusable unstamped patch against exact owner blob
`fdb3c553890488ad1c9da2f38c94a96513e60944`. Not in MA2729.

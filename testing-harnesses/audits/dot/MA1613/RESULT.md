# MA1613: in-place top page for flat multipart listings only

Both arms include MA1612's marker, sort and prefix improvements.
The test-only arm keeps a max-heap of the smallest requested
rows plus one sentinel in the existing snapshot, then sorts
only that prefix. Full sort still handles delimiter groups
and close-sized result sets. Five interleaved pairs, 80 exact
signed pages and all direct identities and cursors preserved.

On 22,000 synthetic pending uploads, CPU ratios vs full sort:
first 1,000 .444, first 16 .227, duplicate-key cursor .600.
Allocation is unchanged because the snapshots contain the same
ptrs. A late flat page slowed in this first run; check whether
selection was reached rather than attributing every difference
to the algorithm. Grouped pages retain their original route.

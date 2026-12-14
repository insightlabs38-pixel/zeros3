# MA2975 · Full-digest rows recover the compact inventory scan

Same compiled kernel, full candidate-set equality and eight
interleaved pairs per cell with the ordinary sharded-map A/A.
Keep 32-byte digests in the contiguous rows instead of rebuilding
them from a 31-byte suffix and its shard for each probe.

At 112,000 records, the full-digest rows used 0.53–0.59× stock
post-GC heap and scan elapsed was 0.78–0.88× stock (7–8/8 lower).
At 20,000, heap was 0.56–0.75× and scan elapsed 0.68–0.79×.
Suffix scans remained slower in the same run. Rebuilding the full
rows was still 1.42–1.71× stock at 112,000 (A/A build noisy);
at 20,000, heavy churn also increased rebuild cost. The
extra byte per row costs much less than reconstruction.

This runs on real Go memory/CPU, but the kernel inputs are
constructed digests. It neither walks native directories nor
includes file metadata or reclamation. The next binding keeps
odd paths, fresh lstat, stable candidate order and all DF92
rotation/overflow rules.

# MA3882: assemble only the requested slice of a verified CAR section
MA3858 reuses authenticated chunks and saves 4.7 MB of data work in a
clustered CAR trace, but still allocates over 10 MB. Each small clip
constructs the whole section only to slice it before writing. Price
emitting just the intersection into one write, after the existing
whole-block fetch and declared-length verification. Bound it to
partial clips of at most 4 KiB; use the old path for full and wide
tail/crossing cases. Keep byte offsets, return errors, and writer call
boundaries. Compare the candidate against both untouched stock and
exact MA3858 reuse and include TAR as an unchanged family control.

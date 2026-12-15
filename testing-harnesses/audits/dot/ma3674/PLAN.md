# MA3674: exact Zstd rank-chain filtering and index population

DF107's remaining seek cost is constructing the same
rank-chain state; explicit sequences are larger. Keep the
same bucket width, ordinal, link sequence and cutoff. Test
two independent changes: compare the four bytes needed for
chain membership rather than extending each match, and
populate through one verified contiguous input span rather
than recomputing its range each iteration. Measure encode,
native exact replay and dictionary-model probes separately,
including repetitive and high-entropy inputs and the uint32
position sentinel. Read actual binary and textual PyPI
members; keep type/shape and compression fixed within all
interleaved arms. No format or storage policy change.

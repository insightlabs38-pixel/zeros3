# MA3674: Zstd exact rank chain cost differs by source family

Two native inputs recompressed with system Zstd 1.5.7 from
exact selected wheel members: 26 rank-coded text blocks
and 72 binary blocks. All unit bytes, recipe bytes and exact
reconstructed compressed bytes matched in ordinary/race.
The standalone oracle also matched full head and previous
state, candidate order and the uint32 sentinel at wrap.

Text, both changes together: parse 69 ms vs 90–96 ms,
replay 45 ms vs 53–55 ms; both beat both stock arms across
all five interleavings. Binary parse reached 244 ms vs
277–296 ms (3/5), but binary replay 206 ms vs 188 ms
(2/5) and one isolated contiguity arm slowed parse. No
consistent allocation change. Keep a no-default conclusion:
exact semantics don't make the hot alternative a Pareto
improvement across authentic family types. MA3678 prices a
separate allocation target on actual ranges.

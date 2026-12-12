# MA2094: exact read and authority portfolio
Pinned baseline `4074ce8cc838b1dfee37962979978d1adcefa1ea`; final
engine `252fae9842613f850ec3ad7ee098e4cb6f6deb65`. This single patch
combines the MA2084 reader portfolio, MA2089 narrower compiled offsets
with exact wide fallback, and the original MA2091 size-gated authority
list work. Regenerated one set of producer stamps.

The individual patch artifacts remain usable; don't stack stamped
standalone patches. The authority parser's original minimum is 4 pieces
in this snapshot; the higher-cutoff trial is independent. No persisted
format or codec changes. This is compatibility and integration evidence,
not a new performance claim. Refer to MA2072, MA2080–82, MA2092 and
MA2093 for the controlled signed, pressure, and resident-memory results.

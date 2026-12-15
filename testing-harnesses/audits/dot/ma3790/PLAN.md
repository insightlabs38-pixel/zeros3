# MA3790: price redundant Git full-object inflation before a new hot path

DF108 already pooled the inflater and judged the remaining leaf
reinflation small on its packs. Use real version-controlled ZeroS3
sources from three immutable owners to build reproducible Git packs
with and without real delta children. Measure Parse and Resolve
separately, count full roots never used as a base, and count their
declared bytes. Match every resolved object ID independently against
Git's reachable object roster.

This is an opportunity ceiling, not a speedup. No repeated validation
is removed, and no mutable ReaderAt is assumed immutable. A later
skip path must preserve the exact zlib/trailer checks, object
identity, source binding, limits, and REF/OFS children. Scope does
not claim the default optimizer should adopt Git representations.

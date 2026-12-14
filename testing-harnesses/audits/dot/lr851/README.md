# LR851 · Avoid rescanning prepared records while choosing a queue cut

A single submission-bounded scan produced the same cut as the existing
two-pass lookahead in 6,144 randomized and four boundary cases. It
visited 49–51% fewer records in the mixed and wide dense examples, but
offered nothing for a single submission. Metadata-only requests had no
record visits either way. This counts operations in a synthetic model,
not time under the engine lock. MA3100 tests the native kernel with
small and metadata-heavy controls.

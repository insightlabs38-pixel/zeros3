# LR845 · Is grouped probing worth pursuing for these anchors?

[Go's 2025 Swiss table notes](https://go.dev/blog/swisstable) and
[Abseil's design](https://abseil.io/about/design/swisstables) use
compact control bytes to find candidates in groups. The
[2026 tiny-pointer table study](https://arxiv.org/abs/2607.28892)
makes a stronger placement/representation tradeoff. These are
useful ideas, not drop-in exact DF94 replacements: the anchor
builder and query use a fixed linear order, first-empty stop,
16-probe limit and a full-tag cap.

On the two frozen LR844 layouts, 75–79% of lookups ended at the
first slot and mean depth was 1.39–1.46. The p95 was three to
four slots. Even an ideal one-group-per-lookup scheme would remove
at most 28–31% of modeled metadata visits, before misalignment or
mask overhead; that is not a CPU bound. Prioritize the simpler
hot/cold split, and revisit groups only if native deep-probe
profiles justify a separate exact traversal.

Reproduce with `node lr845/geometry.mjs lr803/fixture/{libarchive-3.8.7,libarchive-3.8.9}.tar.gz`.

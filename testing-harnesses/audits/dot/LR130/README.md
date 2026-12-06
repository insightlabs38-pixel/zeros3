# LR130: Favor smaller filters, but do not churn the largest
**No engine change.** The current 10-bit uniform split-block allocation
leaves room to lower exact-search work at the same total memory. But
forcing an exact total at every small level update made the largest
filter's block count churn, even when its rows did not change.

- At 1M largest-level keys and a deep 1:8:64 size ratio, the lightly
  front-loaded budget cut all-absent false positives 9,865→5,240 and
  10,014→5,322 across the two independent inputs, at exactly 1,495,040
  bytes. Native timing usually improved but not in every reader mix.
- At the shallower 1:4:12 ratio, front-light cut 8,538→7,630 false
  positives at 1M keys; timing went 56.3→58.3 ns/query in that lane.
  The Poisson-fit variant reduced the count further to 6,834, still
  without a reliable time win. Protecting the largest geometry at the
  expense of the smaller levels was consistently bad for negatives.
- The measured input lists contain SHA-256 digests; these are native
  locator batches, not a claim about disk I/O or a live service.

## Capacity can be stable without an unbounded reservation
A 40-tick front-growth model made the strict fixed-budget variant
change the unchanged largest filter's geometry **40 times**, versus
zero for the uniform incumbent. A 2% soft envelope resized the
small front twice and the largest zero times. This is an estimate of
lost OR reuse, not 40 observed rebuilds. Middle and alternating growth
show the same structural risk.

The native terminal front-growth confirmation used 1,508,800 versus
1,505,280 bytes (+0.23%), cut false positives 9,863→5,311, and reduced
elapsed 57.0→52.2 ns/query. The middle-growth elapsed lane was flat.
A persistent allocator needs explicit sizing ownership and actual
flush/merge replay before it can be selected.

Across 1,715 timed cells, every confirmed native lookup matched its
full digest and every expected hit was retained. See [reproduction](REPRODUCE.md).

# MA4028: DEX scratch and CLR index, not the small offset table

Roslyn: two independent exact 7.07 MB CLR MGS1 rebuilds each
allocated roughly 266.15 MB and 1.060 million objects. Relative
to separate setup-only processes, allocation samples showed:

- CLR replay body about 9.4 MB. That is real but not the main
  source of churn.
- CLR decoder self allocations about 88 MB, class-index self
  allocations 37–38 MB, row-index construction self allocations
  about 30 MB. These are flat, not cumulative, estimates.
- CPU samples also identify identity sort comparisons and prefix
  lookup. Small string/signature allocations matter for count,
  not nearly as much as the repeated index arrays in bytes.

For two 64-run DEX profiles, each 14.8 KB DEX rebuilt exactly.
The replay allocated around 103 MB across each batch (~1.61 MB
per decode); the reader's window accounted for about 67.1 MB per
batch, essentially one 1 MiB backing allocation per decode. That
window was larger than the whole object. MA4046 tests a bounded
capacity without changing read requests; MA4048 separates reuse
of a sorted class permutation from ownership transfer of scratch
row arrays. These are profiles, not projected end-to-end gains.
CPU profiles only cover replay, and memory profiles subtract
fixture preparation; direct allocation counters remain authoritative.

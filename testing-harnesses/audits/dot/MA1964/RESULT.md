# MA1964: Large monotone plans must keep the stock sort

The first-byte in-place sort was exact at 16,384 through
1,048,576 rows and improved ordinary spread or repeated data.
At one million rows, the ordinary spread medians were
366.36→250.33 ms CPU. An ascending-only guard addresses sorted
inputs, but misses the incumbent sort's reverse fast path.

A reversed one-million-row fixture ran 22.73 ms stock versus
472.45 ms unguarded and 400.99 ms with the ascending-only guard.
Do not ship that geometry without a bidirectional workload
guard plus nearly-monotone controls. This packet preserves the
negative results and exact-order oracle.

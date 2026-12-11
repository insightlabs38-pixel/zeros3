# MA1220: last-two LRU guard avoids scanning already recent indexes

Pure metadata cache kernel, not a signed workload. Both candidates
returned exactly the same cached pointers and final LRU ordering
across 1,032,192 lookups. No double accounting or distinct rows
charged. One arm skips a last-key move; the other also swaps the
penultimate key with the last, preserving the exact order.

At 512 rows, the last-two arm used 0.020× paired CPU for hot-two
alternation and 0.020× for a repeated last key. At 4,096 it used
0.004× and 0.002× respectively. The rotating control crossed parity
and last-two medians were 1.003×/1.021×. The last-only arm does little
for alternating pairs. Scale was deliberately synthetic; these
ratios are mostly avoided linear searches, not server speedups.

Measure the actual LRU depth and tail-position composition on mixed
signed requests before selecting either branch. Zero allocations
on broad resident hit lanes represent the existing behavior.

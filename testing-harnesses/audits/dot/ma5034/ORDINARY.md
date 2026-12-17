# MA5034 ordinary: crossed controls isolate grouping in this fixture

First-epoch original provider objects actually removed:

| Bundle layout | Count budget | Source-byte budget |
|---|---:|---:|
| Interleaved | 0 (MA5018) | 0 (new) |
| Clustered | 1 (new) | 1 (MA5028) |

Both new arms reached zero originals after the second pass and carried
33,120 reported bytes each epoch. Then the existing signed offloader
placed the replacements back in one verified provider object of
66,469 bytes in each arm (464,070 bytes of original objects in each).
Both sets of eight signed bodies matched after reopening. The
replacement footprint reduction is expected after pruning; grouping
changed first-epoch release, not the final bytes measured here.

This is a same-price, unpinned, deliberately constructed small panel.
Do not infer prevalence or a default policy. [MA5040](../ma5040/PLAN.md)
checks whether the default online bundler can actually produce the
split geometry without explicit pack-ID selection. Focused race for
these two crossed cells is still active; the earlier two are closed.

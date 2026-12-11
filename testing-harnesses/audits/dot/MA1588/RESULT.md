# MA1588: isolate small-record padding from the inflater tables

DF73/74 baseline. Shadow split of the DF74 inflater pool buffers:
29,060 B combined state versus 12,380 B tables and 16,680 B
padding/copy scratch, requested only by the existing small path.
Decoder logic, limits and padded-byte accounting unchanged.
Two releases (libpng and jq), valid raw DEFLATE streams with/without
preset dictionaries, six interleaved pairs. All 47,232 decodes exact.

| Lane | Cold allocated bytes per first decode batch | Warm CPU medians per corpus |
|---|---:|---|
| Large only | 33,032 -> 13,832 | 1.004 / 1.046 |
| Mixed | 33,032 -> 32,536 | .943 / .992 |
| Small only | 33,032 -> 32,536 | .987 / .970 |

No per-batch warm allocations in the median. Two explicit GCs clear
the pools before a cold batch; this measures pool construction, not
steady RSS or whole-request allocation. The large cold-state win is
clear, but the libpng large timing includes an isolated 4.3x pair.
Do not infer a speed improvement. Next verify request concurrency,
small/mixed responses and actual decoder pool creation in packed stores.

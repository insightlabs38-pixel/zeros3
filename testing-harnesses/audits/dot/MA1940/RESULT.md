# MA1940: Hold out native corpus-derived posting signatures

Three Go 1.27.0 source families each supply actual engine sketches
to 40 ordinary posting runs. 320 matched/missed probes per family;
six rotated repeats per mode. Each ordered ID list matches stock.
Groups of 16 model the bounded signatures used by one target.

| Corpus | Stock CPU ms | Per-feature scratch | Per-target scratch | Stock / per-feature / per-target MB |
|---|---:|---:|---:|---:|
| Compiler SSA | 28.99 | 22.48 | 21.81 | 17.83 / 6.65 / 5.96 |
| net/http | 28.87 | 21.41 | 20.30 | 16.22 / 6.14 / 5.45 |
| archive/compress/encoding | 28.64 | 21.18 | 18.94 | 16.71 / 6.30 / 5.61 |

The extra ownership scope saves ~0.69 MB uniformly and leaves
ordering alone. Merging instead of sorting gives little further
allocation improvement here and mixed timing; leave it separate.
This is native posting lookup only, not optimizer elapsed time.

# MA2685: wide mixed-format holdout for MA2683

Compared the exact original reader plus its importer digest to the MA2683
one-pass reader. Each positive test is four valid manifests, 16,384 total
occurrences; the benchmark is six manifests, 24,576 occurrences; these are
controlled fixtures, in addition to MA2683's authentic curl/engine cohort.

| Mode | Stock median | One-pass median | Allocation |
|---|---:|---:|---:|
| JSON | 17.15 ms | 14.23 ms | ~9.47 MB both |
| Binary | 7.24 ms | 6.84 ms | ~7.91 MB both |
| Compact | 6.27 ms | 7.23 ms | ~7.91 MB both |

Two ordinary runs and one race run preserved exact ref order, all recorded
digests and delivered bytes in every format. Median timings use five
Go benchmark repetitions, not matched alternating processes. Compact
showed a possible ~15% loss, so this is not a blanket speedup or a reason
to carry the change into the sealed stack without a dedicated compact retest.

# MA2702: protect digest sort against highly skewed prefixes

This read-only planner experiment selects the stock or in-place
bucket sort using bounded order/skew samples. The bucket path also
falls back to stock when one first-byte bucket contains over 75%.
Two comparators were tested in the buckets. Every final digest and
length matched stock, including equal-prefix and ordered controls;
the native race check passed.

| Input | Stock | Skew guard + stock bucket comparator |
|---|---:|---:|
| Original CMake | 2.00 ms | 1.00 ms |
| Curl holdout | 0.94 ms | 0.47 ms |
| CMake holdout | 1.03 ms | 0.36 ms |
| Already sorted | 2.12 ms | 2.28 ms |
| Late single swap | 2.47 ms | 2.32 ms |
| All same first eight bytes | 41.97 ms | 36.44 ms |
| 99% same first byte | 34.12 ms | 34.31 ms |

Five-run medians, equal-sized input clones. Ordered controls selected
the old sort. The shape guard removes the pronounced equal-prefix
loss from MA2694; the measurement is still a sort test, not end-to-end
export. Qualify the guarded stock-comparator arm in the actual planner
before any default change.

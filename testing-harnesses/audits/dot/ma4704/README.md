# MA4704 complete: alias-aware retention rejects a width-only rule

Both native arms serialized the exact current DF121 wire DTOs on each
initial response. The fixture held a shared namespace-version-ID bank
alive before and after measurement. It also exercised a single
snapshot-error body aliased across all outcomes, as the engine can do.

At 512 results for each of 256 cached runs:

| Shape | Typed median MB, A / A2 | Encoded median MB |
| --- | ---: | ---: |
| Success, ID already owned | 12.58 / 12.64 | 12.58 |
| Unchanged, ID already owned | 12.58 / 12.64 | 14.72 |
| Mostly skipped | 12.58 / 12.60 | 2.62 |
| Shared snapshot error | 12.61 / 12.69 | 18.95 |
| Individually allocated errors | 26.76 / 26.83 | 18.87 |

The actual memory benefit depends on ownership, not response width.
Do not pick the encoded representation by width alone even if
[MA4700](../ma4700/PLAN.md) passes signed replay. [LR1150](../lr1150/README.md)
proposes a conservative alternative that excludes ambiguous shared
strings and error buffers from savings. This is native heap geometry,
not the frequency of any behavior in deployments.

# MA2021: exact member-anchor reuse within different matcher indexes
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Same genuine
uncached optimizer graphs as MA2014; all signatures and feature/encode
counts unchanged. Store an ordered stream per member (exact base
digest, length, window, sampling bits), charge two columns per anchor
(8 B hash + 4 B offset) plus 64 B per stream. Test-only observer; no
table insertion is skipped, timed, or replaced.

| Family | Member visits | Potential hits at 4/16/64 MiB | Repeated keys |
| --- | ---: | ---: | ---: |
| curl | 121 | 2 / 11 / 31 | 31 |
| nginx | 141 | 1 / 7 / 64 | 64 |

MaxBases 2 and 4 gave the same result. This finds shared member work
even though MA2014 found no whole-index hits, but a practical 16 MiB
LRU only avoided 5–9% of streamed member visits in this model. It can
avoid anchor generation/mixing, not table probing/inserting (the same
collision/drop order must be replayed). Charge excludes source data
already held and actual Go object/cache overhead. This is why a hit
rate is an upper bound, not planner CPU savings.

Keep as a targeted experiment. Next evidence would be ordered traces
testing selective admission and measured phase costs, not shipping a
64 MiB cache because a completion-order hit exists.

Use MA1958/LR620 release stores, set `MA2021_STORES` to a fresh copy,
apply the generator to pinned temporary zeros3.go, copy the test,
and run `go test -short -v -run '^TestMA2021ReusableAnchorStreamOpportunity$' -count=1`.

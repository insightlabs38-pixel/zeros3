# MA883: bounded streak replacement repairs stale SST plan selection on DF63
34,560 exact timed native requests; four modes, five traffic shapes and three shared total cache budgets. Only the new arm swaps one typed plan after the third consecutive SST access, and only if both charged limits still fit; it does not immediately evict an ordinary parsed object. Same DF63/MA866 benchmark base as MA876, no disk or format change.

| 8 MiB shape | Naive shared CPU | Spare-only CPU | Streak CPU | Streak hits / swaps |
|---|---:|---:|---:|---:|
| eight-root cycle | 1.690 | .945 | .892 | 8 / 0 |
| skew | .569 | .902 | .359 | 47 / 1 |
| one phase shift | .259 | .614 | .323 | 58 / 2 |
| short bursts | .672 | .893 | .844 | 22 / 5 |
| solo | .218 | .220 | .221 | 64 / 0 |

Ratios relative to disabled caching; the same four measured mix styles preserve all eight ordinary objects in streak mode, versus 4–5 with naive insertion. The cycling arm avoids the measured naive regression and the mode materially improves stale skew selection. At 2 MiB neither admits usable plans; 96 MiB fits the panel. This does not prove the shared cache remains unaffected when unrelated representation kinds and unseen roots compete. No default. [MA888](../MA888/PLAN.md) tests that actual condition on a faster rebased source.

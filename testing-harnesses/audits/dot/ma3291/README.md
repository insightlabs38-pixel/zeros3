# MA3291: Skip a private memo for one complete piece, not verification

[Profile attribution](../ma3289/README.md) led to a narrow
[trial](single-piece-pin-trial.patch). Resolve the authority record
normally. When a pure pin's single piece equals its declared
body and fits one proof buffer, load it using the normal checked
piece path and compute the full-body SHA directly. The context
still accounts for fetched bytes, but skips creating a private
memo for a piece that the proof will not revisit. Other pins,
representations and deltas retain the existing path.

Across three counterbalanced A/B/A runs on the same 4,096
durable pins as MA3279, allocation fell from 25.80–25.81 MB to
21.05–21.31 MB (18.4% median paired reduction) and counted
allocations from about 156k to 119k. All three pairs beat stock
on allocated bytes. Delta allocation/time stayed within mixed
small-suite readings; do not claim a gain there. Wall time in
the flat trace was lower than the first stock arm in all three
pairs but stock-vs-stock varied: report allocation, not a
guaranteed elapsed win.

Normal and race passed missing/mismatched flat records plus the
original deep-delta damage controls. The applied replay has 18
exact unprofiled phase receipts from two durable cohorts. This
is not whole-command time, RSS, or media bytes. [MA3293](../ma3293/PLAN.md)
qualifies it together with MA3276 under one stamp.

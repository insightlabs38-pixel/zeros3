# LR816 · Budgeted group reclaim depends on an inflated baseline

63 hosted diagnostic runs preserved all live keys and generations
under independent replay after 32 epochs. A 4 MiB input cap cut
copied bytes ~60% and the largest pass ~60% in the median cohort,
with ~3% more modeled final allocated bytes and ~1.9× live tombs.
A 2 MiB cap retained ~16% more bytes and ~4.4× tombs. Oldest-first,
estimated dead bytes and copy-price ratio did not consistently differ
enough to prefer a policy. These are block-rounded models, not ext4.

**Do not read 60% as a native payoff.** The unbounded baseline copied
138–160 MB across 50,000-key traces. It faithfully counts the group
seal in the 75% denominator while only charging deciding record
frames as live; with short records even fully live groups can appear
eligible. [MA2906](../ma2906/PLAN.md) is testing that inference on
actual ext4 stores. First price unbounded behavior after a conservative
fully-live guard, then evaluate caps and remaining tomb debt.

Design sources and assumptions are in [PLAN.md](PLAN.md).
Reproduce: `node lr816/model.js`; full cohort values in
`raw/hosted-result.json`.

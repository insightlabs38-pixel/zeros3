# LR817 · Small all-live guard stops repeat idle copying in the model

The narrow spotless guard copied exactly as much as stock during
all 32 active update epochs. With no further writes, stock still
copied 4.1–4.2 MB on each of three maintenance calls in every
cohort. The guard copied 0.96–1.04 MB on the first idle call and
nothing on the next two. Final estimated block use was identical
in eight cohorts and one 4 KiB block smaller in the ninth. Both
finished with zero tombs, and independent replay matched.

Switching every sealed threshold to valid frame bytes cut active
copying by roughly 88–90%, but retained 16–26% more modeled blocks
after the no-write calls and left 2,590–2,800 tombs. That larger
tradeoff stays out. [MA2906](../ma2906/PLAN.md) is the physical
check of the narrow guard, not the modeled numbers.

Reproduce: `node lr817/model.js`. No native changes in this batch.

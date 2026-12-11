# Journal audit handoff, DF73/74

Pinned base `6a060cad098a2347326645d02fff33bf072a0d93`.

- **Recommended combined artifact:** [MA1589](MA1589/RESULT.md) includes scratch sizing and the same-block paired proof validated on long unsealed tails. Take it instead of stacking source seals.
- **Smaller standalone alternative:** [MA1585](MA1585/RESULT.md) only removes unused or oversized hash scratch. Fits when the code path should stay otherwise unchanged.
- [MA1583](MA1583/RESULT.md) measures cursor allocation and [MA1587](MA1587/RESULT.md) measures actual public cursor CPU on long histories. [MA1584](MA1584/RESULT.md) is the isolated hash-stage upper bound, not application latency.

The separately qualified cold-storage lifecycle artifact is
[MA1582](MA1582/RESULT.md). To combine it with a journal patch or
port to another revision, transplant logic first, regenerate one
producer source seal and validate that final tree. Do not apply a
second standalone source seal to a modified engine.

# MA2876 — Streamed run metadata reduces complete native reopen allocation

Compared the unchanged dense fence, descriptor-table reserve, borrowed
fingerprint/bucket decode, and both on 1,114,112 naturally persisted
rows. Both together used 0.931× CPU, 0.955× wall and 0.758× allocated bytes
versus the fence. Allocation improved in all seven pairs; CPU in four,
so the strong recommendation is a scoped memory improvement.
Borrow alone was 0.842× allocation, reserve alone 0.916×.

All 168 signed ranges, two deep verify controls, and exact physical
pack bytes matched. Header, fingerprint-CRC, and pack-table-CRC
refusals also matched stock exactly on a copied native small run.
[MA2880](../ma2880/PLAN.md) qualifies the combined decoder only on
large runs, leaving smaller runs and worker behavior unchanged.

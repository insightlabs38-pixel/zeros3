# ZeroS3 Dot research state

- MA60 ACTIVE, owner 53a92893ed4ee7fc43f88425909ff561, lease through 2026-12-05T13:34:50Z.
- 500 independent graph partitions plus edge cases match; the 65,536-isolated-node screen allocated 21.0 to 3.15 MB with the flat layout. Pending native accounting and independent selection.
- Search transition budgets are currently coarse: one-node wide results used 512 transitions with budget 1; a 32-member shared group used 12,704; native one-budget control used up to 9 per part. No budget semantics changed. Next: survivor variants, real partition/apply coverage and a separately gated strict-lane quality test.

# DF4 checkpoint

Status OPEN. Native workload and migration comparisons are recorded in
[development evidence](DEVELOPMENT.md). The [confirmation protocol](CONFIRMATION.md)
was frozen before the first timed access to either holdout family.

## Verified so far

- The native DF3 planner selected three relative targets for libuv and two
  for Ninja. It kept ordinary paths in both portfolios. Each request reached
  the actual signed path with verified response bytes or metadata.
- The first independent confirmation completed 129,024 signed requests
  without a recorded mismatch. The raw receipt has 144 complete phase rows.
- The candidate used less CPU than whole-only LRU in all 24 matched phases
  from that confirmation. The median ratios were 0.66 for libuv and 0.35 for
  Ninja. Several p99 comparisons favored whole-only LRU.
- With the retained libevent snapshot, direct CDC used 614,400 B more store
  allocation than keeping the compact plan. Direct conversion cost
  2,572,288 B of writes and restoring the compact plan cost 20,234,240 B.
- The compact -> direct -> compact test preserved exact signed identities
  after reopening. The prototype cache range test checked fallback, slices,
  replacement and charged pins.

## Resume here

1. Complete the reversed independent confirmation and preserve its raw
   receipts. If the process or local inputs were lost, use the frozen
   transcript and fetch script for a fresh verified run, without tuning.
2. Qualify the bounded opt-in implementation against the frozen range
   prototype and focused signed, race, cancellation and interruption tests.
3. Finish the deferred-finalization comparison and distinguish native
   callable choices from the isolated policy prototypes.
4. Report uncertainty, queue trade-offs, eligibility and scope of resource
   accounting. Close DF4 only after the evidence gates have been met.

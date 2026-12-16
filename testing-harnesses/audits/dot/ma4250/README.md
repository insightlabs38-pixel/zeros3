# MA4250: capacity and competing signed traffic change the planner result

Replay the same authenticated archive cohort at 0–32 MiB, reopening
a clean verified chunk cache at each setting. Only the competition
arm interleaves independent signed reads of the current object.
The table captures first and steady passes, packed sources, cache
hits and retained bytes. Layout does not change between budgets.

Ordinary final pass:
* Pythia's non-ZN7 replacement stays at 6.39 MB with zero archive
  hits at every size. ZN7 costs 8.74 MB without reuse, 4.72 MB at
  2 MiB without competition, and nothing at 8 MiB after warming.
* At 2 MiB on OLMo, ZN7's source win in the quiet run
  (4.20 vs 4.62 MB) reverses with signed competition
  (4.86 vs 4.74 MB). The non-ZN7 form still uses fewer source
  calls on both shapes. With competition at 8 MiB, ZN7 moves
  21,642 vs 447,044 bytes on the non-ZN7 form.
* With 32 MiB quiet, both stock histories reach zero packed source
  by the third pass; the first passes still used 2.64/3.00 MB.
  This is admission and warm-up, not a cold-device benchmark.

No shared-cache capacity has a single equivalent effect across
representations or contention. Do not use weight 360 as a new
default. Exact archived and signed bytes in test; these source
counts do not predict client p95 or memory for other populations.
The early fixture-only compile and in-process request-target
failures are kept separate from the qualified measurements.

All 96 common ordinary/race rows match packed input, call counts,
hits, admissions and evictions exactly. Two competing OLMo rows
differ only in observed retained state; the 2 MiB direction reversal
is present in both modes' common replay. The ordinary lane has
224 rows and the race lane independently qualifies the 96-row
capacity/pressure subset. [LR1030](../lr1030/README.md) saves the
five-axis frontier without assigning a single cost or default.

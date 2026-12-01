# DF17 frozen confirmation protocol

Frozen and committed before any held-out object is fetched or measured.
Held-out panel (`fixtures.tsv`): DF16's seven confirmation families, which
no DF17 development step has read, and two families no DF batch has used
(`gzip-tar`, `mime-json`). Acquisition A records every digest; acquisition B
re-fetches in reverse order and must match A (`fetch.py --expect`).
Derived SQLite databases are recorded on A (the local SQLite build differs
from DF16's).

## Configuration under test

`df15DeltaPolicy` (archive order, joint placement, read weight 2, whole
weight 3, MaxDepth 3, exhaustive pass over small partitions) plus
`SurvivorKeep = 1` and:

| Lane | Meaning |
| --- | --- |
| `cdc` | no planner |
| `oldest` | incumbent: visible objective only (DF15/DF16 `delta`) |
| `forbid` | survivors kept CDC (production's newest-order rule on the survivor set) |
| `w1` | **primary**: survivor closure priced at `SurvivorWeight = 1` |
| `w0.5` | secondary, reported, no rule |

Survivor families: candidate-linked contents under one key prefix,
newest by creation time survives (`markSurvivors`). The read-cost memo
is on in every lane.

## Runs (in this order; reversed on acquisition B)

1. `TestDF17Native`, lanes `cdc,oldest,forbid,w0.5,w1`, families in
   `fixtures.tsv` order, `GOMAXPROCS=2`, `ZEROS3_DF17_COLD=1`,
   `ZEROS3_DF8_BUILD_MINUTES=30`, nothing else running.
2. `TestDF17Native` with `ZEROS3_DF17_REPLAN=1` (A only), lanes
   `oldest,forbid,w0.5,w1`.
3. `TestDF17Store`: every compressible family (`caniuse-json`,
   `typescript-js`, `sed-tar`, `libcurl-so`, `caniuse-db`, `gzip-tar`,
   `mime-json`) in one store, same lanes.
4. `TestDF17Frontier` (A only) on every family and on the store, for
   regret and the weight sweep.

A family is *compressible* when any planned lane stores a delta.

## Rules (acquisition A; R6 compares A and B)

- **R1 lifecycle vs incumbent.** For every family and the store,
  `w1` visible + pruned ≤ `oldest` visible + pruned + 4 KiB; and on at
  least two of {compressible families, store} it is ≥ 2% smaller.
- **R2 pricing vs forbidding.** On the store, `w1` visible ≤ `forbid`
  visible + 4 KiB and `w1` pruned ≤ `forbid` pruned + 4 KiB. On every
  family, `w1` visible + pruned ≤ 1.02 × (`forbid` visible + pruned).
- **R3 prediction.** For every planned lane, predicted visible
  (`layout_allocated_bytes`) and predicted survivor closure are within
  max(2%, 16 KiB) of measured visible and pruned pack allocation.
- **R4 access.** For every compressible family, `w1` warm signed 4 KiB
  and 64 KiB p50 ≤ 1.5 × `oldest` at the visible and pruned states.
- **R5 planner resources.** Per family, `w1` optimizer CPU ≤ 1.5 ×
  `oldest`'s and the lane's peak heap ≤ 1.25 × `oldest`'s + 64 MiB.
- **R6 reproduction.** Every allocation cell of B within 4 KiB of A.

Integration decision fixed in advance: if R1–R3 and R6 pass, the survivor
horizon stays an opt-in policy knob with its reporting always on; no
default changes in DF17 either way (production's order differs from the
research order, and a default change needs a separate case).

## Amendment (after acquisition A run 1, before any B measurement)

Run 1 on A measured no signed reads at the pruned state: DF9's survivor
read gate (`df9MeasureSurvivorReads`) admits only its own lane names. The
gate now also opens with `ZEROS3_DF9_SURVIVOR_READS=1`, which
`df17Lifecycle` sets. Run 1 is repeated on A (`conf-a2`) so R4 has its
pruned cells; R1–R3 and R5 are evaluated on the first A run as frozen, and
the repeat is a third allocation reproduction. Rules are unchanged.

# DF24 ledger

Run token `12c83f87e7974670cd57c58edec3dd3f`. Host: 4 vCPU Linux VM, 15 GiB, ext4, Go 1.27.0.

## Reconciliation (at claim, base `506c825`)

* DF23 closed by its legacy completion (report `DF23_EFFECTIVE`, qualification
  receipt for code head 85fdee3, batch index entry); no structured marker.
* Optimizer state: per-pass rebuild of every candidate (`rgBuild` + `generate`);
  reuse limited to the opt-in whole-store no-change memo (C6/C7, misses on any
  change) and DF17's in-pass closure read memo. DF21 placement is incremental by
  default; DF20/DF21 scheduling policies exist only in the harness.
* Ranked cost (DF20 dev eager, 16 epochs): generation 80% (encoding 48%,
  verification 28%), search 10%; unchanged epochs ~34 s each.
* Changed assumptions: DF20's "scoped" policy limits work by prefix only, not by
  change; DF17's model gaps (1.8x cold reads, 7.5x transition writes) are pricing
  questions that DF24's identical-plan design neither fixes nor worsens.
* Hypothesis: content-addressed reuse of immutable analysis makes a pass cost
  proportional to the analysis its change affects. Falsifier: any plan or pack
  difference against the incumbent on authentic histories, or no CPU reduction
  on held-out data. Comparison: base binary vs candidate, plus cache-off control.

## Checkpoints

| commit | content |
| --- | --- |
| 4885c82 | claim |
| bd29800 | plan cache (F/D/E/P/L), settled partitions, work budget, tests |
| 3a4df1c | persistent read-cost table |
| 74cbc39, 9c93082 | anti-thrash budget rule; gofmt (final engine) |

## Deferred (outside DF24's evidence)

* DF17 model recalibration (cold reads, transition writes) and survivor repricing:
  not attempted; DF24 plans are byte-identical to the incumbent's, so they inherit
  its pricing.
* Joint placement, oracle, structural/canonical options: never memoized.
* Real power loss, real media, real cloud: NOT RUN.

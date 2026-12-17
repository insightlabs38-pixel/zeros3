# DF121/122 audit: evidence and review queue

Read-only upstream owner `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`.
[Exact 393-file source pin](owner-df121122/README.md).
Only `audit/dot` receives audit publications; earlier evidence
uses its own named DF119/120 pin.

## Results worth taking forward

- **Full offline verification scratch.** [MA4682](ma4682/README.md):
  same stock proof on real plain, cold, mixed and raw-control packs.
  Cold allocations fell 10.49→5.89 MB per six pack-set scans, and
  mixed 4.85→1.96 MB. Wall results are mixed. [MA4688](ma4688/README.md)
  qualified the clean patch at maximum record sizes and crash cuts.
- **No-write fork descriptors.** [MA4680](ma4680/README.md):
  7.342→0.206 MB per 250 real warm unchanged 12 MiB decisions, with
  same outcomes in normal and race. Fresh forks held allocations
  constant and sometimes took longer. [MA4694](ma4694/README.md) qualified
  the clean method; [MA4696](ma4696/README.md) found ordinary signed fresh copies slower
  in four of five rounds, so default adoption is held. A separate
  [binary-ref holdout](ma4706/README.md) stayed between fresh stock controls.
  [Signed profiling](ma4714/README.md) instead led to [worker scratch](ma4718/README.md):
  fresh allocations fell 28.47→3.37 MB without dropping verification.
  [MA4722](ma4722/README.md) separated FD effects; [MA4724](ma4724/README.md)
  qualified the clean patch with mixed-codec and authority controls.
  [MA4728](ma4728/README.md) separately verified real signed remote reads.
- **Reply retention.** [MA4684](ma4684/README.md): wide completed
  replies retained 18.82→12.58 MB for 256 synthetic runs in native
  Go; the narrow one-error case reversed. [MA4690](ma4690/README.md)
  independently matched initial serialization costs. [MA4704](ma4704/README.md)
  found sharing can reverse the benefit; [MA4710](ma4710/README.md)
  verified a conservative shape guard. No restart durability change.
- **Offload after coalescing.** [MA4676](ma4676/README.md), earlier
  owner: 6 KiB scratch packs fell from 384 KiB of retained blocks
  after direct offload to 96 KiB with fan-in four, with 28 KiB extra
  scoped pre-offload overlap. [MA4692](ma4692/README.md) reproduced
  local savings with live roots but enlarged independent survivors’
  remote units. [MA4702](ma4702/README.md) confirmed it in actual collection.
  [LR1148](lr1148/README.md) separates shared from independent lifetimes.

## Held or deliberately left unchanged

- [MA4686](ma4686/README.md): exact whole offload but only 1% lower
  ordinary allocations and no reliable latency benefit from lazy
  cohort labels. [MA4698](ma4698/README.md) separately cut real planning allocations
  about 29% by retaining existing binary live tables. [MA4708](ma4708/README.md)
  qualified the clean patch and exact metadata residency.
- Source triage: the normal namespace transaction cut cannot hit
  the supposed boundary re-preparation case with its current
  128-entry read-ahead and 64 KiB inline manifests. Do not change
  its snapshot witness or group order to optimize that case.
- Literature: [full carry proof](lr1144/README.md) and
  [current-epoch replay sizing](lr1146/README.md) remain separate
  from physical placement or cross-restart idempotency claims.

[Native and connector-only recovery](run-tools/df121122-recovery.md).

## Closed carry and offload follow-through

- [MA4732](ma4732/README.md) qualifies guarded manifest-locator use.
  [MA4738](ma4738/README.md) measures four comparable dry-run plans
  with 513 live manifests at 44.0→10.8 ms, exact groups; dense use
  stays on the sweep. No upload or WAN claim.
- [MA4730](ma4730/README.md) exact partial expiry: aligned versus
  interleaved 32 KiB groups leave 74.7 versus 186.8 KB remotely at
  eight survivors. [MA4742](ma4742/README.md) measures actual
  replacement proof and grace overlap. [MA4746](ma4746/README.md)
  separates page-rounding, read-ahead and request costs used in
  [LR1152](lr1152/README.md) and [LR1154](lr1154/README.md).
- [MA4760](ma4760/README.md) clean carry candidate only for strictly
  contiguous serial offline raw batches. [MA4762](ma4762/README.md)
  four hard process exits per lane, one signed grouped GET before
  each exit, exact signed restart and canonical retry.
  [MA4754](ma4754/README.md) rules out unguarded spread selection;
  [MA4758](ma4758/README.md) removes singleton page tails.
- [MA4750](ma4750/README.md) clean idle descriptor trim after
  temporary overcommit. Active readers unchanged; next-hot opens
  can rise. The new DF123 atomic marker requires its own composition.
- [MA4736](ma4736/README.md) local grouping cuts read calls and wide
  allocation, not robust elapsed time. [MA4740](ma4740/README.md)
  unused cohort work is held absent stronger online evidence.
  [LR1156](lr1156/README.md) separates speculative metadata overlaps
  from durable reference publication and reclamation.

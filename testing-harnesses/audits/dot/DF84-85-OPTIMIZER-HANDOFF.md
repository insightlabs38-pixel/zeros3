# ZeroS3: optimizer and windowed follow-ons

Read-only source `1e8387833974f850320e4300b07b1a7cdcfc0d91`, engine `2c3f5c89579a6155faf6cfce667ff9c952576f7e`. The [maintenance and remote interaction patch](ma2392/README.md) and its proofs remain separate. No production or research branch was changed by this audit.

## Verified standalone patches

- [MA2397](ma2397/README.md): temporary anchor staging qualified across 1/2/4 workers and four exact fixtures. The pilot saved 20–29% of index-build Go allocations; this is not resident cache memory. Full non-race reuse checks and selected races/builds are reported separately from the 180-second broad race timeout.
- [MA2399](ma2399/README.md): standard writer count corrected independently. Exact planner envelope and piece cuts, focused/race and both build receipts. The bulk-append variant was not selected.

## Measured and under independent qualification

- [MA2398](ma2398/README.md): unconditional compact resident slots can avoid rebuilds near admission thresholds, but the unconstrained CPU tradeoff and exact fixture split argue against adopting them everywhere. [MA2402](ma2402/README.md) and [MA2406](ma2406/README.md) found no broad adoption case; the larger seven-byte holdout preserved exact bytes but did not prevent rebuilds.
- [MA2400](ma2400/README.md): ordered contiguous partition members save 45–76% of partition-specific allocated bytes across four synthetic topology controls, and exact signed optimizer controls passed. [MA2403](ma2403/README.md) passed exact ordering, signed, race and both builds as a standalone slab.
- [MA2401](ma2401/README.md): partition-local solver snapshots kept full authority records equal and copied 24× fewer selections in 24 histories. Whole-pass allocated memory at that scale was unchanged. [MA2404](ma2404/README.md) qualified contiguous and local copies plus the corrected multi-base rollback. [MA2405](ma2405/README.md) measures unused snapshots only after that base qualifies; do not combine before measuring separately.

Use [immutable recovery](run-tools/DF84-85-RESUME.md) for an absent workspace or a lost generated file. The earlier 51-file checkpoint intentionally pins an older immutable audit ref; newer standalone receipts and experiment sources above should be re-read at their published commits. Do not repeat steps that already have verified receipts.


[MA2409](ma2409/README.md) qualified the two optimizer patches together (eight focused, four race checks and both builds). MA2405 proved its scoped copy counts but remains separate.

# LR804: interruption economics at unpublished pack boundaries

[Resumable RocksDB compaction (2026)](https://rocksdb.org/blog/2026/05/19/resumable-remote-compaction.html) persists progress after complete output SSTs, skipping semantically unsafe boundaries. [Apple Cloud Object Store (FAST 2026)](https://www.usenix.org/system/files/fast26-baron-updated.pdf) separates object integrity checks from container scrubs. [Advancing Data Integrity in Linux (FAST 2026)](https://www.usenix.org/conference/fast26/technical-sessions#advancing-data-integrity-in-linux) separates protection across I/O-stack layers; its benefits require a different platform. None justifies omitting a ZeroS3 payload or final file verification pass.

**What transfers.** On the pinned source, ordinary compaction already publishes a complete pack before removing loose inputs (`compactBatch`). A checkpoint across completed packs must not claim those writes are otherwise lost. But an interrupted, unpublished stage aborts its builder (`stagePackWithin`); a large native dictionary or recompression batch can lose that stage's work. A split into new smaller packs isn't a semantics-identical restart: pack dictionary choice, boundaries, IDs, footprint and later I/O can all change.

**Model, not engine performance.** Normalize one unpublished stage to 1. For Poisson interruptions at rate r, finishing a durable interval t with restart on interruption takes `expm1(r*t)/r` in expectation. The script checks the formula against seeded Monte Carlo, charges an overhead at every new boundary (including the last), and also tests the no-failure limit. It assumes instantaneous retry, no unrelated work, no extra input/metadata, and no changed compression/dictionary outputs. At r=0.01, four boundaries costing 0.5% each lose 1.62%; at r=0.25 they save 7.30%. These rates are sensitivity points, not cloud or operation estimates.

**Decision.** Keep whole-pack durability as is. Before a prototype, collect actual active-stage elapsed time and lost-work counters by exit reason (especially deliberate yields versus lost processes), then compare identical work on slow cold encode and a normal hot control. Only if that places a meaningful workload above break-even, investigate epoch-bound restart of a complete staged physical prefix. Checkpoint only native boundary state; verify the final pack normally. Record both copied and rewritten bytes plus exact IDs, and compare post-prune physical footprint and signed range costs. Do not add a format change or default based on this model.

The separate [RocksDB checksum-handoff example](https://rocksdb.org/blog/2022/07/18/per-key-value-checksum.html) informs MA2816's narrower experiment: reuse only a CRC from the same validated canonical bytes and still reread the full footer and run the original payload policy. A CRC and body digest are not interchangeable.

A stronger candidate for a later measurement is the separate
`replacePacksTo` carry path: it stages **all** replacements before any are
published and cleans the staging files on return. That deliberately keeps
an unreadable source from causing partial publication. Finishing a
staged file is not equivalent to advancing the durable store. First
measure discarded complete staged bytes on natural cancellation. If
material, keep draft identity and recoverable progress separate from
promotion: bind any reusable draft to the immutable input set, exact
encoding policy and intended output plan, and rerun the normal verification
and late readability gates before touching source packs. This is a
design question, not an implemented resume behavior.

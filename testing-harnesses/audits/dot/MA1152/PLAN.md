# MA1152: rebase the serving portfolio to closed DF69/70

Read-only `research/next` closed both batches at `08fcb4bc81baa544ca6de6cd497847a66afe47a3` (DF69_COMPLETE, DF70_COMPLETE, DF69_DF70_INTEGRATED). Engine Git blob `a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3` and SHA-256 `e23656a27154fa6fe44ba87f953754e567f9440e00e7cc94a202492ba33ee2e6` verified. Preserve all DF67/68 historical rows, scenarios and results; do not pool source versions.

Port only the already qualified MA1147 combined serving patch, excluding its old whole-source generated stamp. Dry run and application preflight used zero fuzz; line offsets were allowed. Recompute producer source and check keys, native same-UUID FIFO, signed packed whole/ranges, stale-root guard, bounded read cases, latest DF69 replay and DF70 prefetch tests, strict producer and race. This produces a new audit artifact, not a production merge.

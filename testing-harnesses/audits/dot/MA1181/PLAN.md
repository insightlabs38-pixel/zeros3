# MA1181: qualify the lazy serial tier-copy scratch

Keep the same pack reader, staging sink, read lengths, syncs, hash checks
and publication. Allocate lazily and reuse only within one CLI applied
batch. Single-copy and other callers retain their original behavior.
Prove exact signed retries across varied source sizes and one/many
packs, normal and race, plus existing adoption/reopen/crash lifecycle.
Producer identity and zero-fuzz recipe as usual; no combination with
the planner and status patches.

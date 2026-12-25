# Beyond DF189

- **A mark's audit as a scan in turns.** Explicit passes scan everything to audit the graph. Slices already read all manifests in 8 to 64 marks; if they also counted into a second table of a bit per entry, a finished turn
  would prove the same as an explicit scan. It needs a rule for what changes during a turn.
- **Peak by budget.** A scan could hold the set of live digests in sorted runs on disk and merge them against the pack indexes, which are sorted too. Memory would then be constant; only worth it for stores of tens of
  millions of objects on small machines.
